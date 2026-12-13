# Ideate verdict — release-binary-retention

**Verdict: reframed.** Recorded on 2026-12-13 by abcd's idea-admission protocol —
primary-source research, a grill against the existing record, and an
independent adversarial review. This record exists so the idea is not
re-litigated: it stands whether the idea lived or died.

Composed under the ideate page's prompt_version 1.1.0: the version of the rules
the run states its legs followed.

## The idea

The product thinker proposed that each release cut delete the binaries of earlier releases automatically while keeping their tags, so anyone who still needs an old version can rebuild it from source. Before 1.0 every earlier binary would go. After 1.0 the default, which each repository could change, would keep one binary: the newest stable release before each breaking change, and no earlier non-breaking ones. After 1.0 those kept versions might also need security fixes backported to them.

## Where the idea came from

No source: the idea entered the gauntlet with nothing behind it but its own words.

## Leg 1 — Primary-source research

Every load-bearing claim checked against its primary source, never a
secondary citation. A claim marked quoted was checked only against the
source the idea came from, which proves the quotation and not the claim.

| Claim | Primary source | Finding |
|---|---|---|
| GitHub can delete a release asset or a whole release while its git tag stays; the tag goes only when asked for | https://docs.github.com/en/rest/releases/assets | verified |
| With immutable releases on, assets cannot be deleted; only the whole release can, and its tag name can never be reused | https://docs.github.com/en/code-security/supply-chain-security/understanding-your-software-supply-chain/immutable-releases | verified |
| A Go binary can be rebuilt byte-identical from its tag (Go 1.21+, CGO off, -trimpath, same toolchain); ldflags version stamps are not covered | https://go.dev/blog/rebuild | verified |
| The Go module proxy keeps a module version's source after the origin is gone, on a best-effort basis, and keeps no binaries | https://proxy.golang.org/ | verified |
| Under SemVer, major version zero promises no stability, so anything may change | https://semver.org/spec/v2.0.0.html | verified |
| Keeping and patching older major lines for a set window is the usual model for security backports | https://go.dev/doc/devel/release | unverifiable |
| An attestation is found by digest and survives deleting its asset, so only a byte-identical rebuild matches it | https://docs.github.com/en/rest/users/attestations | unverifiable |
| Package managers that pin a release asset URL and sha256 break when the asset is deleted | https://docs.brew.sh/Cask-Cookbook | unverifiable |

## Leg 2 — Record grill

Does the brief, an intent, an ADR, or a principle already cover,
contradict, or supersede this idea? Every hit is cited by record id, and
every id resolved in this repository when the verdict was recorded.

| Record | Relation | Note |
|---|---|---|
| dcn-2610140000000003 | covered | Before 1.0 nothing older than the newest release is offered; earlier Releases were deleted by hand with tags kept. This is the idea's pre-1.0 half, already ruled. |
| iss-2610141938299842 | covered | Open: automate that deletion in the release workflow, since the hand deletions recur at every cut. |
| itd-70 | contradicted | The retention intent. Its stub keeps the newest release per MAJOR.MINOR line, and its later research argues for keeping every release. |
| itd-108 | contradicted | Asks whether immutable releases mean the prune should be retired; the idea must answer it. |
| iss-282 | covered | Nothing carries out retention yet; a ruling says to automate it and plan itd-70. |
| iss-2608271804188295 | covered | itd-70 is still a stub awaiting its planning interview. |
| dcn-2609290000000011 | covered | Holds the ruling to automate retention and plan itd-70. |
| adr-2609231048308186 | covered | The plugin catalogue pins the latest release archive by URL and sha256, so only older releases may go; the launch brief's newest-per-line rule, which also prunes tags, is recorded here as the nearest citable record. |
| itd-2609151658486398 | contradicted | Published advisories carry patched_versions naming releases the prune would delete; no support window or backport rule exists. |
| adr-37 | covered | Before 1.0 a breaking change bumps the minor version, which defines a breaking release for the rule. |

### Searches

| Terms | Places | Count |
|---|---|---|
| release asset | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 11 |
| retention | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 54 |
| retain | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 59 |
| prune | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 147 |
| delete release | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 0 |
| older release | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 30 |
| previous version | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 7 |
| rollback | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 46 |
| downgrade | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 40 |
| pinned version | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 6 |
| backport | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 0 |
| support window | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 1 |
| immutable | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 50 |
| reproducible | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 42 |
| rebuild | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 168 |
| no old-version | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 0 |
| compatib | .abcd/development/intents/; .abcd/development/decisions/adrs/; .abcd/development/principles/; .abcd/development/research/; .abcd/work/decisions/; .abcd/work/issues/; .abcd/development/brief/ | 139 |

## Leg 3 — Adversarial review

Conducted fresh-context and off-policy by an evaluator that did not carry
out the research and received the idea as an artefact of unknown
authorship — the evaluator-outside-the-loop principle applied to ideas.
Each reviewer's attempts, verdict and sources are kept under its own label.

Current state: ignored. The reviewers judged the idea as an ambition for
the product this repository builds: a gap between the idea and what the
product ships today was out of scope as a kill, and reads as what the idea
implies building.

### Reviewer reviewer-a — reframed

- **partial** — The need is to stop offering old builds, and the idea never says what deletion buys over an unlisted release
- **partial** — Immutable releases make deleting binaries while keeping the release impossible; only deleting the whole release works, irreversibly
- **partial** — Rebuilding from the tag needs the pinned toolchain and is byte-identical only under unverified conditions, so it is not an equivalent fallback
- **partial** — Deleting at the cut removes the only rollback target before the new release is proven
- **partial** — The post-1.0 rule reads both as one binary per major line and as one binary in total
- **partial** — A kept binary with no promised backport stays on offer while vulnerable
- **fatal** — As a default for every managed repository the rule irreversibly deletes products the tool knows nothing about
- **survived** — Practice converges on keeping every release

What the idea implies building:

- A release-workflow executor that deletes superseded Releases after publish, verification and the catalogue repoint
- One recorded rule replacing itd-70's stub and the brief's newest-per-line rule, answering itd-108
- A per-repository retention setting, off by default in managed repositories, with a dry-run preview
- A support-window and backport record
- A verified rebuild recipe, and an update command that refuses a pruned tag clearly
- A fix for the container blueprint's pinned download URL

Sources consulted: dcn-2610140000000003, itd-70, itd-108, https://docs.github.com/en/code-security/supply-chain-security/understanding-your-software-supply-chain/immutable-releases, https://go.dev/blog/rebuild, https://semver.org/spec/v2.0.0.html.

### Reviewer reviewer-b — reframed

- **partial** — The cut deletes the only rollback target when the new release is least proven
- **partial** — A rebuild from the tag has no provenance unless byte-identical, and an air-gapped user cannot rebuild
- **fatal** — Every URL-plus-sha256 pin breaks at each cut, fatal for a managed-repository default
- **partial** — The only patched download may sit behind a breaking bump, and after 1.0 no window obliges a backport
- **partial** — Published versions are immutable by convention and the forge is hardening that
- **fatal** — Applying an unconfigurable pre-1.0 deletion to any managed repository is a destructive default
- **partial** — The wording leaves one-per-major versus one-in-total, and which files go, undefined
- **survived** — The need is real for the product's own repository before 1.0

What the idea implies building:

- A retention executor that deletes Releases, keeps tags and reports what it removed
- A grace period and a guard for the catalogue pin
- update to an old tag, and the container blueprint, refusing with rebuild-from-tag guidance
- A per-repository retention setting, default off
- An ADR settling itd-70 and itd-108 with a post-1.0 support window
- A verified rebuild path with digest comparison against the attestation

Sources consulted: dcn-2610140000000003, iss-2610141938299842, itd-70, itd-108, adr-2609231048308186, itd-2609151658486398, https://docs.github.com/en/rest/users/attestations, https://docs.brew.sh/Cask-Cookbook.

The reviewers agree, so no ruling was needed.

## Rejected alternatives

- **Keep every release forever (itd-70's research)** — Contradicts the pre-1.0 ruling dcn-2610140000000003, and SemVer 0.y promises no stability; tags and the module proxy already keep version identity and source.
- **Newest release per MAJOR.MINOR line, pruning tags (the launch brief's recorded rule)** — Keeps several lines before 1.0 against the ruling, and deleting tags removes the rebuild path the idea relies on.
- **Delete only the binary assets and keep the Release** — Immutable releases forbid deleting assets; only whole-Release deletion works on a repository that turns the setting on.
- **Deletion on by default for every managed repository** — Both reviewers found it fatal: it irreversibly breaks URL-and-checksum pins in products abcd knows nothing about.

## The reframing

Retention governs what a repository offers, and it is carried out by deleting whole Releases, never single assets and never tags, only after the new release is verified and every live pin, the plugin catalogue first, has moved to it, with the previous release kept for a short grace period. For abcd's own repository before 1.0 that means the newest release only, as dcn-2610140000000003 already rules, with iss-2610141938299842 automating it. After 1.0 the last release of each major line is kept for a stated support window inside which security backports are owed, and withdrawn or marked unsupported when the window ends. For any other repository abcd manages, retention is off by default and opt-in at any version, the default being a preview of what a prune would remove; a kept tag is described as the source remaining, not as a substitute download.

## What follows

The idea as posed does not survive, but the reframing recorded above
does. Any graduation to a draft intent carries the reframing, not the
original wording.
