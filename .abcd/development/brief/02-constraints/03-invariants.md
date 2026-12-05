# Invariants

> **Status: LIVE.** This file is the canonical home for the project's invariants — the properties the system preserves regardless of how it is built. A new invariant lands here in the change that decides it (adr-49, adr-50 set that precedent). Related rule detail still lives in [`05-internals/04-universal-patterns.md`](../05-internals/04-universal-patterns.md), the visibility rule in `04-surfaces/`, and the command-acceptance sections; those are cross-references, not the register.

## Properties the system must preserve regardless of how it's built

The following are non-negotiable invariants — any architectural choice that violates them is wrong even if it works.

1. **Transparent prompts** — every question abcd asks through the host's question tool (`AskUserQuestion`) carries abcd's header, the question's number (`Q1`, `Q1a`, `Q2/5`), and shows current state, consequences of each option, and how to change later. No silent defaults. The header is what the guard checks a question by: a question carrying it is held to the asking rules before the person sees it, and one without it is another tool's (itd-2610230756259215 decision 36). Setup (`abcd ahoy install`) meets the rule in two steps ([adr-2610241101463288](../../decisions/adrs/2610241101463288-setup-asks-short-questions-and-lists-its.md)): one plan screen accounts for every change and every default before anything is written, stating them as counts whose answer `?` lists each one, each default with where to change it, and each setup question is one line whose answer `?` shows the whole question, current state, consequences and how to change later, before asking again. See [`05-internals/04-universal-patterns.md § 1`](../05-internals/04-universal-patterns.md#1-transparent-prompts).

2. **Adapter over native default** — every capability abcd once delegated to a bundled tool has a native default; the external tool is an opt-in adapter over the same seam ([adr-22](../../decisions/adrs/0022-bundled-deps-as-pluggable-adapters.md)). A missing or misbehaving adapter degrades to the native path; abcd never blocks on an absent tool. That covers those adapters; a tool a repository itself needs is invariant 26's. See [`05-internals/04-universal-patterns.md`](../05-internals/04-universal-patterns.md).

3. **Native default front door** — abcd's logic lives in a transport-agnostic Go core; the CLI is the reliable default front door that exercises it, and every capability is reachable with no plugin host present ([adr-23](../../decisions/adrs/0023-transport-agnostic-core.md)). Additional front doors (MCP server, markdown plugin surface) are thin adapters over the same core. See [`05-internals/04-universal-patterns.md`](../05-internals/04-universal-patterns.md).

4. **JSON internal, MD render** — all inter-agent data is JSON; markdown is a render step. See [`05-internals/04-universal-patterns.md § 4`](../05-internals/04-universal-patterns.md#4-json-internal-md-render).

5. **Visibility is one switch** — `repo.visibility` (private | public) is the single switch governing what gets committed. No per-subdirectory exceptions. If sensitivity is a concern, set visibility=public (which gitignores the entire `.abcd/` namespace). See [`05-internals/03-configuration.md § 1`](../05-internals/03-configuration.md#1-visibility-driven-gitignore-policy).

6. **Lifeboat is always *output*, and disembark never writes to the source** — the lifeboat is regenerable, and it is written **out-of-tree** to an operator-chosen `<dest>`, never back into the repo being read (`disembark pack <source-repo> <dest>`). Operations history lives at the operator level, `~/.abcd.noindex/voyage/<source-root-sha>/`, keyed on the root-commit SHA like the history store — never committed, and never accumulated as stale snapshots. Per [adr-35](../../decisions/adrs/0035-lifeboat-as-coverage-experiment.md), superseding adr-4's in-tree `.abcd/lifeboat/` and `.abcd/development/voyage/`. See [`02-constraints/01-platform.md § Lifeboat path`](01-platform.md#lifeboat-path) and [`04-surfaces/03-embark.md § 7`](../04-surfaces/03-embark.md#7-voyage-layout--embarkdisembark-provenance-and-history).

7. **Implicit operations never touch the network** — abcd asks the network
   nothing on its own: implicit checks read only disk state; a fetch happens
   only when the user invokes a verb or flag whose documented meaning is that
   fetch; provisioning fetches only a manifest-named, pinned,
   checksum-verified artifact. No version-discovery request exists anywhere
   in abcd ([adr-38](../../decisions/adrs/0038-implicit-checks-are-disk-only.md)).
   One is admitted, by a standing yes the person gives on their own machine,
   and no code makes it yet
   ([adr-2611251808065076](../../decisions/adrs/2611251808065076-abcd-asks-for-its-newest-release-on-a.md),
   which refines adr-38 for that request alone).
   Tier-1 paths are enforceable in the zero-network test harness.
   The reservations on the shared remote (itd-2609091034175565) are fetched
   and pushed only by verbs whose documented meaning says so: `reserve`, whose
   meaning is one fetch of the reservations and one push to the record's
   `abcd/reserve/` branch (reading the `abcd-reserved/` branches an older
   release wrote as well), and, for a release, the forge client's withdrawal,
   admission and re-arming of armed merges, with a comment on each pull request
   ([`37-reserve.md`](../04-surfaces/37-reserve.md)); `reserve --sweep`, whose meaning is one fetch of
   the reservations and the default branch and, with `--apply`, one push per
   spent branch deleting it, leased on the tip it judged
   (iss-2610142200389875); and `peers`, whose meaning includes one fetch of
   the reservations, where every fetch of the reservations, theirs and each
   one below, also copies `origin`'s `v*` tags into `refs/abcd/release-tags/`
   (`+refs/tags/v*:refs/abcd/release-tags/v*`), outside `refs/tags/`, so it
   never makes, moves or deletes a tag of the checkout's own; `build`, whose
   meaning includes the run's reservation as it starts or resumes (a fetch and
   one push, the spec's footprint or the issue's `found_at` naming the files)
   and, with `--release`, a fetch and one tombstone push; `drain`, whose
   meaning includes one fetch of the reservations and origin's default branch
   at the start of every move but one waiting out its next probe of origin,
   which the move plans from (`--dry-run` fetches
   nothing and reads that view as last fetched, with its age), reserving each
   issue before its judgement is asked (a fetch and one push; an issue or
   footprint another copy holds in the move's view is passed over with
   neither), releasing that reservation when no lane will open on it (a fetch
   and one tombstone push over the commit the drain's reservation made, and
   only while it is still the tip: on a yes; on an answer over an issue that
   has left the eligible set; when the judgement it was taken for is
   superseded, the order now asking another issue, nothing eligible left, the
   drain stopping, or a no answered once the window has elapsed; on a lane's
   start refused or failing; and on a request whose reservation lapsed
   unanswered; on a yes the tombstone carries the hand-back's kind and the
   blob id of the issue's record on origin's default branch), pushing the
   tombstone a handed-back lane's step could not push (a fetch and one push,
   carrying the lane's hand-back kind), and renewing, at half its lease, the
   reservation of each lane parked at land and of the lane in progress, on
   every move that neither waits on origin nor stops at a given-up outage,
   waiting on the pace or a judgement or not (a fetch and one push, spc-2610161044461448
   step 7), where a move that finds a lane parked at land also makes one
   listing of the person's latest pull requests through the forge client
   (`gh pr list`), which reads every parked lane's pull request (step 8), and one
   fetch of the default branch to find the merged lanes, each finished by the
   landing's last step with its tombstone, a tombstone over a lane it hands back
   as stuck or closed, and the publishing of a hand-back a yes could not publish
   (a fetch and one push, over the issue's next release or as the first commit of
   a branch origin no longer holds); `implement status` and the load gate's
   waiter (`implement load --wait` or `--race-gate`), whose meaning includes
   renewing, at half its lease, the reservation of each run they reach (a fetch
   and one push); `implement widen`, whose meaning is a fetch and one push of the
   wider footprint; and
   `implement step` and `implement receipt`, whose meaning
   includes renewing the run's reservation at half its lease, the land
   fence's fetch and renewal before the landing pushes the lane's branch and
   again before a merge is armed, and the tombstone once the run's last lane
   lands or an issue lane is handed back, the latter carrying the hand-back's
   kind and the issue's record blob, and once a discard leaves nothing of the
   run to land or settle, and one read of a lane's pull request's state through
   the forge client when a discard ends a lane at work or handed back that
   opened one (or, for a lane pushed with none recorded, one listing of its
   branch's open pull requests), and, in an issue run, the sync step's
   fetch of origin's default branch, at each sync: before the landing's
   records, and again when the open pull request starts to conflict at its
   arming or its merge wait (spc-2610161044461448 step 13), and, while an
   armed lane waits where a merge queue gates the default branch, one
   GraphQL read of its pull request's place in the queue through the forge
   client at each step, then, for one the forge holds `CLEAN` outside the
   queue, the land fence and one enqueue call pinned to the pushed head (or,
   refused past its grace, one withdrawal and one re-arming of its
   auto-merge), and, for one that left the queue disarmed, the release holds'
   fetch and two REST reads naming the merge group's failed check, a watch
   a drain's move also takes for each parked lane its landing armed that its listing shows armed and
   `CLEAN` or disarmed (spc-2609212015054359 step 5); the land fence's fetch is made before it
   judges a release hold whether or not the run holds a reservation
   (itd-2609151838312703 C7); and `land`, whose meaning includes one fetch of
   the reservations before it pushes, arms or queues anything, for the same
   release-hold judgement. The release tags each such fetch copies end a
   release hold.
   `build next`'s exclusions, `build <itd-N>`'s peers check and every render
   of a reservation or a hold read the view as last fetched, from disk, and
   never ask the forge's user endpoint. Each act above that writes a
   reservation may also make one call to that endpoint when git's identity
   does not name the holder (invariant 10). Each such act that the fetched
   tip shows reserves afresh (a reservation over no tip or a released one, or
   a take-over, whether `reserve`'s, a `build` start's or a `drain` lane's,
   each lane asking at its own reservation, not once at the drain's start) may
   also make, after its fetch and before its push, one call to the forge's
   repository endpoint for each of origin's push URLs on github.com, to ask
   whether it is a fork. An answer is kept for the process, so a later act
   asks nothing about that repository; a call that failed is held a minute
   and made again by the next act after that, at most one a minute for a
   repository. A renewal (however it was asked for) and a release never make
   it, but for a drain's reservation that renews this copy's lapsed one,
   which is the drain's hold afresh and makes it as a fresh one does, and an
   unanswered call lets the act through with a warning (spc-2610161044461448,
   step 10). `reserve --holder`'s meaning is that user-endpoint call alone,
   and nothing else, made in either of two cases: (a) git's identity is a
   person's but carries neither a GitHub no-reply address nor a machine key;
   (b) git's identity is not a person's (unset, or a machine's), in which case
   the machine key is skipped.
   The status branches (itd-2609151838312703, `abcd/status/<holder id>` on
   `origin`, one per person, the `abcd-status/<holder id>` an older release
   wrote read as well; a branch made before the holder id is named by a
   username) are fetched and pushed only by verbs whose
   documented meaning says so: `announce`, whose meaning is one listing of
   the status branches on origin (`git ls-remote`), then one fetch of the
   first 500 status branches whose names are holder ids or lower-case GitHub
   usernames, those past the 500 counted and not fetched, the sender's own
   wherever it sorts, and origin's default branch (and a second, of those
   status branches alone, when the default branch cannot be read), preceded,
   for a record item in a clone that names no default branch of origin, by one
   `git ls-remote --symref origin HEAD`, which writes nothing, then one push to the sender's own status
   branch, with one more listing and fetch after each push origin refuses, to tell a push that landed anyway and a lost race from another
   refusal, and one more push for each of at most three retries after a push
   that lost a race, and, as a reservation act may, one call to the forge's
   user endpoint when git's identity does not name the sender (invariant 10).
   The namespace is never fetched by a glob, since two names differing only
   in case break such a fetch on a case-insensitive filesystem, and a branch
   is fetched only when the listing names it, since a fetch naming a branch
   origin does not hold yet fails. The embargo check an announcement passes reads only this machine's
   store. `status`, whose meaning is one listing of the status branches on
   `origin` (`git ls-remote`), then one fetch of the reservations with their
   release tags, of the first 500 status branches whose names are holder ids
   or GitHub usernames in lower case, those past the 500 counted and not
   fetched, each by its own refspec so a case-colliding name is never
   fetched, and of origin's default branch, then one read of the forge's
   record of who pushed (`gh api`, the repository's activity record) for each
   status branch holding a standing announcement it has not asked about.
   abcd's own pushes for an item announce first, by `announce`'s own code
   (iss-2610161645224876, dcn-2610170655202547): `land`, whose meaning
   includes, after its release-hold fetch and before its push, `announce`'s
   listing, fetch and push of `merging <item>` for each issue, intent or pull
   request its branch's own commits name in a `Refs:`, `Resolves:` or
   `Delivers:` trailer, with the user-endpoint call `announce` may make, and
   no push to the branch until each has reached `origin`; and `implement
   step`, the step `build` and `drain` drive, whose meaning includes the same
   for a lane's own record before the landing pushes the lane's branch. An
   item the sender's own status branch, as that fetch brought it, already
   announces is read from disk and not sent again. A push a person types with
   `git push` posts no announcement, and the pre-push hook neither fetches nor
   pushes a status branch. The
   prompt hook shows the announcements, the doubts and the release holds from
   the last completed fetch, from disk alone, and asks the network nothing.
   The away mode (itd-2610180912189125) is the person's word that sessions
   work on while they are away: setting it (`abcd mode autonomous`) invokes,
   for as long as it holds, the stop check's one read of the forge at each
   turn's end, at most one listing of the open pull requests through the
   forge client (`gh pr list`: head and base branch, author, body, merge
   state, review decision and check rollup), every open one when the
   person's forge login is known, so another person's pull request can be
   told from the session's own, and the person's own alone when it is not,
   under a ten-second deadline, with
   no cache, so a run of eight blocked stops costs up to eight bounded
   listings. A listing that fails or is late is named as not read, never
   hidden, and the check judges from disk alone: every pushed branch of the
   session's own is compared with the last-fetched default branch, naming
   when it was fetched, and a reservation is never reported as carried by no
   pull request. Whenever the away mode does not hold, the stop check reads disk
   only, and no turn's end touches the network, held by
   `TestPresentReadsDiskOnly`
   ([adr-2610181003541997](../../decisions/adrs/2610181003541997-the-away-mode-s-stop-check-reads-the.md),
   which refines adr-38 for this verb's meaning alone).
   While the person is present, nothing but the findings list
   (itd-2611251831138387) holds a stop: a closing text whose block or words
   put an entry of the session on the list under abcd's home holds that
   session's stop once for the entry, read from disk alone, and an entry the
   words alone made holds nothing while the person is present. While they
   are away the list's hold is one answer with the away check's own.
   `landings` (itd-2610301850454860) reads the default branch as this
   checkout last fetched it, and fetches nothing and pushes nothing: its
   meaning is reads through the forge client (`gh api graphql`) of each pull
   request its range names whose answer its cache does not keep, in batches
   of up to twenty, asked again in halves, within a bound, where a batch's
   answer is too large or carries an error naming no one pull request, and a
   read of a squashed revert's pull request body for the forge's revert line,
   asked apart on every listing. The local tier keeps only the answers that
   cannot change (one accepted for its row, one saying the pull request
   merged as another commit, the forge's word that a number names no pull
   request); every other answer is asked again on the next listing, and no
   body is kept. A trace makes the same reads over at most two listings.
   `sweep` (itd-2610222214476887) fetches before it judges: origin's
   branches, pruned, then the reservations and origin's default branch. Its
   meaning also includes the forge client's reads of origin's repository and
   of its pull requests, and, under its applying form alone, a push deleting
   each merged branch on origin that nothing still needs, under a lease on
   the tip that was judged, with origin asked for its default branch and tip
   around each such delete, and the reservation sweep's workflow started
   through the forge client (`gh workflow run`) with its newest run read
   back. It never pushes a reservation deletion itself.
   The spot-check's store (itd-2610301750162657, `abcd/spotcheck` on
   `origin`, read from `abcd-spotcheck` while only an older release's name
   holds it) is fetched and pushed only where a landing has just been proved:
   `land` once a re-run finds the branch landed, and `implement step` once a
   lane's landing is proved, whose meaning includes the spot-check's
   observation. While the window has not passed the observation reads the
   store as last fetched, from disk, and makes one push of the records this
   checkout holds that origin's copy lacks, or nothing when it holds none.
   Once the window has passed (or before the first window opens) it makes one
   fetch of the store's branch, one fetch of the drand beacon's round that the
   window's close fixes, asked by number over HTTPS from `api.drand.sh` (then
   `api2.drand.sh`, then `api3.drand.sh` when one before cannot be reached),
   within ten seconds in all and only once that round is published, the
   landings reader's forge reads for the window, and one push of the cycle,
   each tried once more after a fresh fetch when origin refuses it.
   Only typed fields leave the machine: a record's free text stays on its local
   copy.
   Setup (`abcd ahoy install`) downloads abcd only on a yes to the question
   that names the download, the release and the file it is written to, which
   is that fetch's documented meaning: the release's binary for this computer,
   checked against the release's `checksums.txt` and the build provenance its
   release workflow signed before anything is written, exactly as `abcd
   update` checks a swap
   ([adr-2610241101463288](../../decisions/adrs/2610241101463288-setup-asks-short-questions-and-lists-its.md)).
   The release is the one the running abcd was stamped as, or, in a source
   checkout of abcd, the newest release tag the checkout holds, read from
   disk; no version-discovery request is made.
   Inbound, abcd listens on a network only through the dashboard, only while
   someone has started it on purpose, and only for the people let in: it
   listens on this computer's own Tailscale addresses alone, never every
   address, never through Serve or Funnel, and lets a connection in only when
   Tailscale's own lookup of its address names a person's device, never from a
   header ([adr-2610032150581128](../../decisions/adrs/2610032150581128-abcd-is-reachable-on-a-network-only.md),
   which refines adr-38 without superseding it). One package alone opens a
   listener, held by `TestOnlyTheDashboardOpensAListener`
   (`internal/surface/dashboard`); a later listener is admitted only by
   amending that record in the open. Its amendment of 2026-10-14 admits one
   second listener, the brief session's relay (`internal/surface/session`).
   The same package also opens, only while the session setup waits for
   GitHub's answer to the sign-in app's manifest, a listener on this
   computer's loopback address.
   The relay is started on purpose and listens on loopback unless an address
   is chosen on that run. On a person's machine it is reached through
   Tailscale Serve, never Funnel. It admits people by the host's join code
   and by GitHub's own answer on a presented token, and it holds no project
   content at rest.

8. **Acceptance discipline applies uniformly** — every intent's press release is followed by a `## Acceptance Criteria` block in Given-When-Then format (per itd-1). The brief's press release and surface chapters carry an `## Acceptance` block in the same format. The format is uniform across the boundary; the *home* differs to match the nature of the work. See [`01-product/03-mental-model.md`](../01-product/03-mental-model.md).

9. **Corpus documents and ledgers never leave the user tier, and a public citation requires both gates** — what crosses from the sources corpus into any repo or render is citation data only, never a document or an influence ledger; and a citation becomes public only when the source's `permission_status` permits *and* a human has flipped the ledger line's `cited_publicly` flag. Per [adr-41](../../decisions/adrs/0041-corpus-trust-boundary.md); consumed by itd-76, itd-126, itd-127.

10. **Remotes are read freely, written only on explicit request — and the caller's identity comes from caller-local facts** — no verb mutates remote state (settings, rulesets, environments, roles) except a dedicated, confirmed apply verb that owns its bootstrap ordering and refreshes the committed mirror in the same change; and any probe that needs the caller's identity derives it from caller-local sources (git identity, the noreply-embedded login, `$HOME`), plus the token `gh` resolves from this session's environment, asked only for its account's login and id, with the endpoint pinned to github.com, never from who owns the remote. The reservation holder, which is also an announcement's sender, is the one lookup that consults the token, in one resolver (`internal/core/claim`) every consumer shares, and in this order: the noreply login in git's `user.email`, then the machine key `reservation.github_username`, then the token. When git's identity is not a person's (unset, or a machine identity as the attribution gate judges an author), the token alone is used, its account authors the act's commit, and the identity git had is shown nowhere. The login the resolver yields is never pushed in a trailer or a ref name: a reservation's holder and an announcement's sender, and the status branch's name, are the caller's opaque holder id, minted once into their own home (`~/.abcd.noindex/holder-id`, iss-2610290809526033), and the login serves locally alone, to tell the caller's own holds made before the id. If every step fails, the act refuses loudly, naming the failure's class and never the identity it rejected. A git branch push is not remote configuration: a reservation (`abcd reserve`, a branch under `refs/heads/abcd-reserved/`) writes history to a branch, not the remote's settings, so it needs no apply verb and may be renewed by the verb that holds it (itd-2609091034175565 decision 12). An announcement (`abcd announce`, a branch under `refs/heads/abcd-status/`) is a branch push on the same terms: it adds history to the sender's own status branch, never changes a setting, and needs no apply verb; the ruleset that keeps that history (`.abcd/work/rulesets/status-protection.json`, adr-2610150729333337) is remote configuration, applied by a person and mirrored in the same change. The sender is resolved as a reservation's holder is, by the same resolver in the same order, the token included: when git's identity is not a person's, the token's account sends and authors the announcement, and the identity git had appears in no output, commit, trailer or ref. Reading the announcements (`abcd status`) writes nothing remote: it reads the forge's record of who pushed each announcement, a read and never a write, only to show its sender as verified, doubtful or claimed, and it needs no identity of the caller's. Per [adr-44](../../decisions/adrs/0044-remote-mutation-and-caller-identity.md); consumed by itd-92 and every later remote-touching verb; already enforced in the launch scanner (iss-283).

11. **Record ids are collision-proof by construction and capture-stable** — the mint never allocates by looking at the current maximum (two minters sharing a stale view must still produce distinct ids); an id, once minted, is never renumbered; the grammar stays numeric so every id-consuming surface holds one parser; and a configured forge allocator allocates numbers only — offline it falls back to the native scheme loudly, and capture never blocks on network. Per [adr-45](../../decisions/adrs/0045-record-ids-are-timestamp-numeric-and.md); implemented by itd-114; asserted by the record-lint uniqueness detectors, which stay armed as the scheme's fail-safe.

12. **Persisting the hook binary never weakens the verification posture** — the spc-21 fetch-time invariants (same-origin checksums pinned to one release, HTTPS-only with `-q`-first curl and the proxy/CA scrub, no environment seam for origins) hold wherever the artefact lands; every promotion of a persisted artefact — cache → plugin root, cache → PATH, PATH refresh, migration seed — re-verifies against its recorded `binary_sha256` and refuses loudly on a mismatch; the cache's own trust is established against the release's published `checksums.txt` when online (its co-located record proves corruption, never tamper) and falls to corruption-evidence only offline, the success notice naming which trust it rests on; and ownership of a persisted file is recorded provenance, never content-guessing, reachable without any harness variable so the terminal verbs can prove it; and SessionEnd performs no network work — the exit path never bootstraps, fetches, or refreshes anything (landed with iss-2608210934566223, pinned by `TestSessionEndNeverBootstraps`); and the cache reaches PATH only through a home-scoped attestation the environment cannot write — the bootstrap writes `~/.abcd.noindex/cache-attestation` (data dir, manifest-authenticated hash, trust) only after establishing manifest trust, never offline, and the owned-copy promotion accepts a data dir, whichever route named it, only when that record names the directory and the hash its co-located record carries (GHSA-4q78-ccfv-f374, amended 2026-09-15). Per [adr-2609151706587280](../../decisions/adrs/2609151706587280-the-cache-reaches-path-only-through-a.md), which supersedes [adr-46](../../decisions/adrs/0046-persistence-never-weakens-the.md) and carries its five decisions forward; consumed by itd-132 (spc-35) and every later verb that moves the artefact.

13. **Decoration never reaches a machine-consumed stream, and untrusted text never carries ANSI** — ornament (colour, block art, attribute sequences) renders only on an interactive TTY, from trusted-static content (compiled-in art and tables, build-time-baked identity text); non-TTY stdout, `--json`, hook injections, and quiet modes receive no decoration bytes; every runtime-read string is `termsafe`-sanitised before it joins a rendered line; and `--no-color`/NO_COLOR strip colour without stripping content — degraded output is never blank. Per [adr-49](../../decisions/adrs/0049-terminal-emission-discipline.md); implemented first by itd-112, consumed by itd-2610030810370060 and every later decorated surface.

14. **The construal stands in the record; its history does not, and automated readers never read the history** — elicitation has exactly two outputs: the brief and the ledger receive committed products only (confirmed content, with provenance), and the construal *as it presently stands* — the framing section's statement, the glossary's committed terms, the committed scope — is committed record, admissible to every reader including the cold reading; declined construals, superseded terms, the reasoning that settled a terminological dispute, and every other framing trace live on a local ledger side in the `.abcd/.work.local/` tier — per-worktree, never committed; no review agent, validator, lint, or reading consumes that side, unconditionally and under no flag, and the transcript is discarded once both outputs are written. Per [adr-50](../../decisions/adrs/0050-framing-traces-never-enter-the-record.md) as refined by [adr-55](../../decisions/adrs/0055-the-construal-stands-in-the-record-its.md); consumed by itd-142, itd-143, itd-86, and the cold-reading input assembler.

15. **Reading contexts and the ledger never meet, and the transcript store has an enumerated consumer list** — a reading receives its input only through the assembler: anything not positively included is excluded, a record type unknown to the include list is excluded by default, invocation carries no prose — the operands are a position and a target state, each a shape-validated closed form, and nothing else; what the reading is handed comes from the committed preset for that position, applied by the assembler with no operand, and a repository path is never accepted at the invocation (per [adr-2609021016286571](../../decisions/adrs/2609021016286571-the-invocation-is-a-position-and-a.md), which supersedes adr-58's scope operand and restores the 2026-08-28 M8 ruling; the comparative position derives its widening run from the record, per [adr-2609021016272867](../../decisions/adrs/2609021016272867-the-comparative-reading-receives-one.md)). The instrument's own output is never its input, with one positional exception adr-2609021016272867 states: at the comparative position, two body fields of one derived widening run's items are admitted as that reading's candidate set, and everything else in the readings store stays excluded — and the reading runs context-isolated — the assembled input is its entire working set, and no repository or home path enters its context. The scribe context is the inverse: ledger content only, never the shipped repository as an object of judgement, and not a transcript consumer. No session holds both a reading and the ledger: every reading bundle and every scribe context carries a per-run context stamp, and the session store's separation check reports a retained transcript carrying both stamps of one run, reports what it saw when none does, and reports the property as unobserved rather than clean when no transcript carries any stamp (per [adr-2609021016275803](../../decisions/adrs/2609021016275803-no-session-holds-both-a-reading-and-the.md)). The session-transcript store (`~/.abcd.noindex/transcripts/<root-sha>/`, or `<repo>/.abcd/.work.local/transcripts/<root-sha>/` for a checkout declared in `~/.abcd.noindex/local-transcript-roots`, per [adr-2610031751066232](../../decisions/adrs/2610031751066232-the-transcript-store-is-spelled-under.md), which carries [adr-2609091248201071](../../decisions/adrs/2609091248201071-the-transcript-corpus-is-a-sibling-store.md) forward under the renamed home) is reached through one door — the `history` verb surface — by an enumerated allow list and nothing else: the custodian writes (`capture`/`drain`, redact-on-write, fail-closed), the custodian reads (`list`/`show`/`staged` — the researcher's warm-consultation door), lifeboat interpretation (disembark session-hunting, consult-only on the source machine; transcripts are never packed into a lifeboat payload absent the publish gate), session-separation evidence (metadata only, never bodies), and — config-gated, off by default — memory curation. Every other surface is denied: the cold readings structurally (store outside the repo tree by default and, when pulled in, under the `.abcd/.work.local` tier the assembler denies by segment, drops by the tracked-set intersection and refuses by asserted exclusion; positive inclusion, isolation, transcript-class sentinels in the read-block eval), everything else by this enumeration. A new consumer is a change to this invariant, never merely a code path; mechanically, only the history core package touches the store's path, held by `TestOnlyTheHistoryPackageNamesTheStorePath` (`internal/core/history/store_boundary_test.go`): it parses every non-test Go file under `internal/` and `cmd/` and refuses a string literal spelling the store — the user-level default, the opt-in per-repo pull-in, the declaration that enables it, or the legacy location the corpus was moved out of — anywhere but that package, with each exception declared by file and by literal so a second spelling is a new decision. The cold-reading assembler's exclusion row is the one declared exception, because it names the path in order to deny it and never resolves, reads or writes it.

16. **An exclusion control asserts only what it can prove** — a control that cannot examine an input refuses it, naming it, rather than admitting it silently; an attestation (a manifest, receipt or verdict) never states more than the examination behind it establishes, so a scan that ran and found nothing and a scan that never ran do not produce the same artefact; and where a system admits inputs through one surface and examines them through another, the two surfaces describe one set, whichever of them has to move, or the attestation marks per item what the examination did not reach (an opted-in source or test item a reading is handed travels whole and marked unscanned, per the 2026-09-02 ruling that refines adr-56). Per [adr-56](../../decisions/adrs/0056-an-exclusion-control-asserts-only-what.md); the `loud-staging` principle applied to a control rather than to a stage; implemented first by itd-194 over the cold-reading assembler, whose floor declined to scan what it could not parse while the manifest asserted the exclusion anyway, and inherited by every later verb whose output is an attestation a third party relies on.

17. **An intent owns one or more specs, and it ships when its last spec closes** — the intent↔spec relation is 1:n: an intent that has been thought through stands as written, so a spec that delivers only part of it is closed on its own terms and a new spec is minted for the remainder and attached to the same intent (spec closed X, spec open Y, intent still `planned/`); closing a spec never ships an intent that still has an open spec, the intent moves `planned/` → `shipped/` on the close after which no open spec names it, that move stays automatic and never hand-asserted, and the `--impact` judgement `shipped/` requires is demanded at that transition and at no earlier close. More than one spec naming one intent is the normal state and not an ambiguity; a bundle ([`04-surfaces/05-intent.md`](../04-surfaces/05-intent.md)) is the opposite relation (N:1, several intents sharing one spec) and is untouched. Per [adr-2609151513118583](../../decisions/adrs/2609151513118583-an-intent-owns-one-or-more-specs-and-it.md), on iss-2609100508566552. The carrier of the link is the spec's own `intent:` field — the intent's scalar `spec_id` names the spec it was planned with, and the set is derived from the back-links, so no record needed editing to hold the new shape. `intent.Reconcile` asks whether any other open spec names the intent instead of refusing the two that do, `abcd spec close --remainder <slug>` mints the follow-on spec in the same operation, and the three readers that assumed one spec per intent now ask the 1:n question: `lint.SpecLinkIndex.SpecsForIntent` derives the set, `spec_lifecycle` checks the back-link by membership rather than equality, and the release cut's `staleIntents` asks whether a planned intent has any OPEN spec rather than whether its spec has closed.

18. **Shape claims in the brief's surface chapters are derived, never hand-authored** — every flag and sub-verb the chapters under `04-surfaces/` state comes from the command tree, through one generated appendix at the end of each chapter under `04-surfaces/`, composed from the walk that builds the compatibility snapshot, with one exception: a chapter's `## Sub-verbs` table (adr-40 §6) and its standard note are hand-written, and `surface_coverage` checks them against the snapshot in both directions. A chapter whose command the tree does not register carries the same block saying there is no shipped surface. The prose above the appendix states no flag the tree registers and no sub-verb written as an invocation, and says why a surface exists, what it refuses and which trade was made. The appendix carries flags and sub-verbs only: exit codes, output fields and behavioural claims stay prose and review-grain until the binary records them where a generator can read. Per [adr-2609231028044006](../../decisions/adrs/2609231028044006-surface-chapter-shape-claims-are-derived.md), delivering itd-147. Held by `TestSurfaceAppendicesMatchCommandTree` and `TestSurfaceChapterProseStatesNoShape` (`internal/surface/cli/brief_appendix_test.go`), which run in `go test ./...`. `surface_coverage` stays the row-level presence check over the surfaces index and each chapter's sub-verb table, and says so in every finding. The invariant holds those chapters only: a shape claim elsewhere in the record is not checked by it. How a chapter is added is in [`04-surfaces/README.md` § The generated appendix](../04-surfaces/README.md#the-generated-appendix).

19. **A machine takes an issue alone only when its fields say it needs no decision** — an unattended drain takes an open issue only under the drained repository's own rule, read from an accepted decision record in its own store carrying the four `drain_` fields, and refuses a repository without one, or with a partial, malformed or ambiguous one, never falling back to a looser or a stricter rule. Under that rule it takes an issue only when no record in its `blocked_by` is still open, its category and severity are ones the rule takes, it carries no `decision_needed:` marker, it carries a `remedy:` other than `none (filed automatically)`, the value an automatic filer writes when it has no fix, and its remedy does not open "Waits on" nor is its deferral live at the current anchor tag (every new issue carries a remedy; a record filed before that carries none and is listed as ineligible); every other open issue is handed back, listed as ineligible or unreadable, or skipped by the rule that excluded it, each with exactly one disposition. Whatever the record says, an issue whose `related_intents` names an intent is handed back by the rule `promoted`, so a machine never takes alone an issue an intent already owns; a record the consistency pass files is not one, since the intents it names are the two its contradiction is between: it is judged by its other fields as if it named no intent, so one its other fields do not hand back or skip waits for a person's remedy as any automatic filer's record does, while an intent it was promoted into, which names it back in `related_issues`, owns it as any intent does (ruling H12, dcn-2610161425496537). abcd's strict baseline takes the fixable set (`bug`, `documentation`, `drift`, `inconsistency`, `tech-debt`, `ux`) at `nitpick` or `minor` and hands every `security` issue to a person; a repository's record may narrow it, and may loosen it to `major`, `critical` or `security`, and every floor loosened is named by the dry run and at the start. A host judgement over the remedy may only hand an issue back, never let one through, and the classification is re-derived every run rather than written onto the issue. The one write a hand-back makes to an issue it does not promote is the decision-record marker: a hand-back that turns on a rule about trust or safety writes `decision_needed:` holding its question onto the open issue and changes nothing else in the record, minting no decision record (itd-82 decision 10); it is the hand-back's flag, not the classification, and an issue carrying `decision_needed:` is handed back by the rule `decision-needed` until a person writes the decision record and takes the field out. abcd's own repository states the baseline in [adr-2609291342092738](../../decisions/adrs/2609291342092738-a-drain-takes-an-issue-alone-only-when.md), from itd-82 decision 4 and the product thinker's rulings BX2 and H11; the record is read by `drainrule.Load` in `internal/core/drainrule/drainrule.go`, the rule is `eligibility` in `internal/core/capture/eligible.go`, reached through `capture.PlanDrain`, and `TestAbcdsOwnDrainRuleIsTheStrictBaseline` holds abcd's own record to the baseline and to this citation.

20. **A workflow asserts a person's authorship only inside a declared bound, and a machine never becomes an identity on the commit** — a bot-opened dependency bump is re-authored only when its author and the run's actor are a bot the repository's declaration names, its branch lives in the repository under the row's prefix, it carries one commit by that bot, and that commit only modifies files the row names at the directory the bot's own configuration declares; anything else is left alone with the failed clause named. The re-authored commit carries the owner the declaration names as author AND committer; the GitHub App that pushes it is never either, so the attribution gate stays unchanged and judges it like any other commit. The bound judges which files change, never their content, and that residual is accepted on the record. The App's credentials are Dependabot secrets, and while the owner or either secret is missing an in-bound bump is refused by name — the workflow never pushes with its own token and never keeps the bot as author. Per [adr-2609292116133348](../../decisions/adrs/2609292116133348-a-dependency-bump-inside-the-bound-is-re.md), on iss-2609221820487644 and itd-2609221842494980; the bound is `scripts/dependency-reauthor.sh`, byte-exact with the template `abcd launch scaffold` lays, held by the tests in `internal/core/launch/scaffold/dependency_reauthor_test.go`.

21. **abcd keeps its folders out of desktop indexing only by changing its own folders, never the computer's search settings** — a folder is kept out of the desktop indexer's work only by a change to that folder itself, inside the space abcd already owns (a name the indexer honours per folder: the `.noindex` suffix the home carries, `~/.abcd.noindex`); abcd never edits the computer's search settings or its search privacy list, never asks for administrator rights to do so, and never touches a folder outside its own space, and a person who wants a system-wide exclusion sets it themselves. No interface reports whether a folder is scanned, so whether an OS version honours the name is a dated receipt per version (the first, 2026-10-04 on macOS 27.0, is the research note [`2026-10-04-noindex-scan-receipt`](../../research/notes/2026-10-04-noindex-scan-receipt.md)); a version that stops honouring it is a finding put to the person, never an escalation to system settings. Pinned by `TestNoCodeNamesTheSearchSettings` in `internal/abcdhome`. Per [adr-2610030720195401](../../decisions/adrs/2610030720195401-abcd-keeps-its-own-folders-out-of.md) (itd-2610030720038073).

22. **A private advisory stays private until it is published, and abcd acts on GitHub for it only on an approval per act** — a private security advisory's record never enters the public ledger while the advisory is unpublished: it lives only in the embargo store, a detached worktree in the machine-scoped worktree store that is never committed, and every verb that touches the store refuses one that is on a branch, tracks a private record, or lies inside the checkout; nothing public carries an unpublished advisory's id, its reserved CVE id, its title (save a public-track advisory's, whose issue is fixed in the open, and, in the check of a commit range or a file alone, a closed advisory's, which its reporter chose and nothing will publish) or the location of the private records, and the outbound check refuses an artefact that does, naming where without repeating it; and publishing or closing an advisory on GitHub happens only on the person's explicit approval of exactly the plan or text shown, one approval per act, never supplied by an agent on its own, refining [adr-44](../../decisions/adrs/0044-remote-mutation-and-caller-identity.md)'s confirmed remote write. Ruled by [adr-2610120558328615](../../decisions/adrs/2610120558328615-a-private-advisory-s-record-never-enters.md), accepted by the product thinker on 2026-10-12. Consumed by itd-2610112239022766 (`abcd embargo`).
23. **No work-in-progress branch reaches the default branch, and a receipt-less push is admitted only for a host connector's declared work-in-progress prefix** — a cloud session abcd starts pushes its work, checked or not, only to `<wip-prefix><item-id>`, where the prefix is declared by that host's connector (never named in the core or the hook), ends in the path segment `abcd-wip/` with at most one segment before it, and is one entry in the pre-push hook's declared list of receipt-less prefixes, with its own commit shape (a valid record id after the prefix, every pushed commit passing the attribution gate) and this rule as its record; every other branch still needs a preflight receipt. A required check on the default branch's ruleset refuses any pull request or merge-queue entry whose source branch holds the segment `abcd-wip` or whose diff adds a cloud report file, and the work reaches the default branch only through the person's own collect, which re-runs preflight on a copy on their computer and mints the receipt there; no receipt minted in the cloud is trusted. The hook is not the boundary (`--no-verify` skips it); the required check, the ruleset and the collect are. Ruled by [adr-2610120937435856](../../decisions/adrs/2610120937435856-a-cloud-session-s-unchecked-work-goes.md), decided by the technical facilitator on the product thinker's delegation of 2026-10-12. Consumed by itd-2610120738075547 (work handed to cloud sessions).
24. **A session's checklist names a credential only by its kind, scope and expiry, never its value or anything that retrieves it** — the checklist abcd keeps for a working copy, which every session start in that copy adds back to the session's context, a compaction's included, and which every later session there reads, records a credential an item needs only as three typed fields: its kind and what it reaches, each from a closed list, and when it expires, a time or `none`. The schema has no field for anything else, and its strict decode refuses one (`TestDecodeIsStrict`, `TestValidateNamesTheOffendingField` in `internal/core/checklist`). It holds no secret, no part, hash or encoding of one, and no pointer that hands one to its reader (an environment variable's value, a key file's path, a keychain item's name, a command that prints a token): every write, made through `checklist.Update` in `internal/core/checklist/store.go`, runs every field through abcd's native secret scanner and refuses a match, naming the field and the pattern kind without echoing it (`TestWriteRefusesASecretInEveryStringFieldKind` in `internal/core/checklist`), and the checklist verbs exit 2 on that refusal (`TestChecklistRefusesASecretWithoutEchoingIt` in `internal/surface/cli`); `checklist.Read` refuses a file that matches, that git tracks, that group or others can read, or that another account owns, and falls back to the last good copy, which only a checked write produces and which is judged the same way (`TestHandEditedSecretNeverBecomesLastGoodAndTheReaderFallsBack`, `TestLastGoodComesOnlyFromACheckedWrite`, `TestReadRefusesAChecklistTheCheckoutDidNotWrite`, `TestReadRefusesAChecklistAnotherAccountOwns`); and no reason the reader gives quotes the file, in the store or at a session start (`TestReadReasonCarriesNoRepositoryTextOrCheckoutPath`; `TestSessionStartFallsBackToTheLastGoodCopyWithoutEchoing` and `TestSessionStartNeverInjectsTheScannerConfigsText` in `internal/surface/cli`). The scanner catches the shapes it knows, and the rule binds whatever it misses, a pointer written as plain words among them. The hooks that read the list do so within their own deadlines, so a list git did not answer for in time is left out rather than read as one that names nothing (`TestSessionStartChecklistReadKeepsTheDeadline`, `TestSessionStartSpentDeadlineRunsNoGit`, `TestHookStopChecklistReadKeepsTheDeadline`, `TestHookStopChecklistDeadlineLeavesNoNoteWhilePresent` and `TestHookStopIncompleteReadingLeavesNoNoteWhilePresent` in `internal/surface/cli`). A writer killed at a random point of its write, inside a write the scanner refuses as well as a kept one, leaves no byte of the refused secret in the tier, a torn temp file included, and the reader the list whole (`TestCrashLabKilledWriterLeavesAReadableList` and `TestCrashLabTornTempIsNeverRead` in `internal/core/checklist`, run 1,000 times in [the crash lab's study](../../research/notes/2026-11-25-checklist-crash-lab-study.md)). The rule says nothing of a power cut: itd-2610170638184486's first spec (spc-2610230805429429) is closed with its kill loop, and the two hard power cuts and the live capture in a real session have not run; both are owed in the remainder spec, spc-2611251849050328. Ruled by [adr-2610222026265719](../../decisions/adrs/2610222026265719-a-session-s-checklist-names-a-credential.md): the rule by the product thinker on 2026-10-22, its enforcement decided by the technical facilitator on their delegation. Consumed by itd-2610170638184486 (every session keeps a checklist).
25. **Coordination between headless agents has a deadline on every wait, a fence on every claimed act, a version check on every record, and a credential of its own for every lane abcd launches** — a wait abcd makes on a slot, a dependency, a claim, a merge or another session must end by a stated time derived from the records when they are read, never from a process staying alive, and must end in a refusal naming what it waited on and for how long. A push or tag abcd makes under a claim must travel in one atomic push with the claim's renewal, so a moved claim refuses the whole push; a queue entry must re-read the claim's tip just before it enqueues and name the head it expects, which leaves a window of one call this rule states rather than claims closed, and a claim whose holder stopped renewing must be retaken only after its expiry plus a fixed delay. A reader meeting a coordination record whose version is above its own must refuse it, naming both versions. A build or drain lane abcd launches on its own must act on the forge only under a short-lived token issued for it through abcd's GitHub App, reaching git and the forge only through abcd's own credential channel, and must start only where the person's saved forge login is absent, after a check that reads only signals carrying no secret and names where it found a login; the person's own sessions keep their login. Nothing builds these yet: this rule binds itd-2610170634394993 when it builds them, and until then nothing in the binary enforces it. Ruled by [adr-2610222026262980](../../decisions/adrs/2610222026262980-coordination-between-headless-agents-is.md), accepted with the product thinker's sign-off of 2026-10-23 and narrowed the same day to the lanes abcd launches. Consumed by itd-2610170634394993 (several headless agents work one repository).
26. **A repository names the tools it needs, and only a person says where they live** — this binds abcd as it builds itd-2611041815429986, and nothing enforces it until that intent ships. A repository's list and version files must be read as data, must never be executed and must never supply a location. A tool's location must come from a person at a terminal, must be bound to the file's fingerprint, and must never be accepted because a copy is on the PATH. This must be described as a filter against mistakes under adr-42, never as a boundary on the person's own account. It sits beside invariant 2, which covers adapters over abcd's own native defaults: a repository's own tool has no native path to degrade to, so refusing a run on one falls here. See [adr-2611041815445203](../../decisions/adrs/2611041815445203-a-repository-names-the-tools-it-needs.md).
27. **The store deletes only what passes its proof of belonging** — `abcd ahoy worktree prune` removes a directory from the machine-scoped worktree store only when git, run from this checkout, lists it as a worktree, its real path is directly inside this repository's lane `~/.abcd.noindex/worktrees/<root-sha>/`, and its own answer for the common directory is this checkout's. A directory that fails any of the three is reported and left in place, and so is a worktree outside the store, abcd's embargo store in the lane, one another account owns, one git has locked, prune's own working directory, and one an unfinished build run holds. A store level that is a symbolic link, belongs to another account or that others can write stops the run before anything is judged, and a `--yes` name the lane does not hold refuses the run before anything is removed. The removal is `git worktree remove` without `--force`, so git checks the tree and the lock again as it removes, and prune deletes no branch and nothing git did not delete. Held by `TestPruneLeavesWhatFailsTheProof`, `TestPruneKeepsWhatItCannotReclaim`, `TestPruneKeepsLockedOwnCwdAndHeld`, `TestPruneNeverTouchesTheEmbargoStore`, `TestPruneKeepsAWorktreeAnotherAccountOwns`, `TestPruneRefusesAStoreItCannotTrust`, `TestPruneOneRefusesANameNotInTheLane` and `TestPruneRefusesAYesNameNotInTheLane` in `internal/core/ahoy/worktree`, and `TestAhoyWorktreePruneRefusesAStoreItCannotTrust` and `TestAhoyWorktreePruneKeepsWhatTheLoopHolds` in `internal/surface/cli`. It is the reclaim half of [adr-2609091248200336](../../decisions/adrs/2609091248200336-a-tool-never-creates-directories-in-user.md), which [adr-2610031751065746](../../decisions/adrs/2610031751065746-the-worktree-store-lives-under-the.md) carries forward under the renamed home: a tool that must not create in the user's space must not delete there either. See [`05-internals/03-configuration.md` § The worktree store](../05-internals/03-configuration.md#the-worktree-store). Consumed by itd-2609091014076309 (the worktree store).
28. **Two places decide who facilitates, the repository's committed value first, and an agent sets neither** — the technical facilitator's mode is what the repository commits as `facilitator.mode` in `.abcd/config.json` on its default branch, read at the tip as the object store holds it (`auto` enforces auto for everyone who works in it, `human` prevents it); where it commits none, the person's own global setting, `facilitator.mode` in `~/.abcd.noindex/config.json`, read only under the home the account database names for the account; and with neither, a person. There is no setting of a person's for one repository, and no flag, environment variable, branch or working-tree file sets `auto` or decides the mode. Every reader (the merge gate, the guard's judgement of a merge command, the prompt line, the board and the status row) answers through one resolver, `resolveMode` in `internal/core/landing/config.go`, and a second reader of the key beside it fails `TestEveryReaderOfTheModeAnswersThroughTheResolver` in `internal/core/landing`; the order is table-tested in `TestTheProjectDecidesThenThePersonsGlobalSetting`, and a file of per-project entries in abcd's home decides nothing (`TestASettingForOneProjectIsNotRead`). The merge gate, which `abcd land`, the build loop, the drain and a re-arm all ask, holds two rules beside the order. It arms, in no mode, a pull request that sets, alters or removes the committed line or leaves it unreadable, read at its head against each of its merge bases with the default branch's tip, in the merge of its head into that tip, and, unless the ruleset mirror at that tip names a merge queue that merges or squashes, any pull request with a commit touching `.abcd/config.json` (a merge commit only where its file is none of its parents'), since abcd does not judge what a rebase replays, and says the person merges it on the forge's page (`TestAChangeToTheCommittedModeLineIsNeverArmed`). Where `auto` is the person's own global setting, it arms only a pull request the forge account abcd runs as opened, judging anyone else's as `human` judges it (`TestAPersonsGlobalAutoArmsOnlyTheirOwnPullRequest`, both in `internal/core/landing`). The shell guard does not yet hold either rule for a merge command an agent types, and an arming of abcd's own at such a head is taken off on a definite refusal at the local head, but not where the gate's answer is one it could not read, nor when the default branch moves after the arm; both are spc-2611262159212693. Setting the person's own value is the person's act, done today by editing that file by hand, since no abcd verb sets it yet: the guard refuses an agent the verb itd-2611252049031692 plans, `abcd facilitator auto|human`, under any program name ahead of its being built, and a shell line or host file tool that writes, moves or removes the global settings file, and each refusal says how the person sets the mode today (`TestTheFacilitatorRefusalsSayHowThePersonSetsItToday` in `internal/core/guard`) (`TestSettingTheFacilitatorIsThePersonsAct` in `internal/core/guard`, `TestGuardHookRefusesAFileToolWritingTheFacilitatorSetting` in `internal/surface/cli`), a filter for mistakes in the sense of [adr-42](../../decisions/adrs/0042-guard-parse-layer-is-a-mistake-filter.md). Ruled by the product thinker on 2026-11-26 and recorded by [adr-2611262044127943](../../decisions/adrs/2611262044127943-the-project-s-committed-facilitator-mode.md), which reverses in part [adr-2610150603484802](../../decisions/adrs/2610150603484802-a-fresh-install-s-facilitator-is-a.md). Consumed by itd-2611252049031692 (who decides the facilitator's mode).
