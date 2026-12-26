# Branch rulesets and repo settings — committed mirror

The rulesets applied to this repository's default branch, to abcd's reservation
and status branches and to its branches as a whole, and the repository-object
settings that sit behind a separate API, mirrored here in normalised form (name,
target, enforcement, conditions, bypass actors, rules — no volatile ids or
timestamps) so every gate claim in the contribution documents has a source of truth
in the tree rather than only a web console.

- `main-protection.json` — deletion/force-push protection, the required
  status checks (strict; the file's `required_status_checks` list is the
  count, each pinned by `integration_id` to the app that reports it, so a
  status set by anyone else does not satisfy it), and the merge queue. **No bypass actors**: nobody
  merges past a red required check.
- `main-review.json` — the pull-request rule requiring a code-owner review.
  Its approval count is 0, and the repository has no code-owners file, so the
  rule names no owner and requires no approval: only an account with write
  access or above can merge, which is the repository's maintainer test. The
  publish surface is listed in `.abcd/work/publish-surface.txt`. **No bypass
  actors.** It is a separate ruleset so that a bypass, if one is ever added,
  cannot also cover the required checks: a bypass covers every rule in its
  ruleset. abcd's build and drain lanes arm auto-merge only where a ruleset
  requires an approval, so in this repository they leave their pull requests
  open for a maintainer to merge.
- `reservations-protection.json` — deletion and force-push protection for
  `refs/heads/abcd-reserved/**`, the branches `abcd reserve` pushes
  (itd-2609091034175565). It is its own ruleset because it guards abcd's
  reservation namespace, not `main`: a reservation ends with a tombstone pushed
  as a fast-forward, never a deletion or a forced push, and the committed
  pre-push hook refuses both only for a push made through the hooks. The land
  stage reads only the rulesets that target the default branch, so this one
  never changes how a lane merges. Ruled by the product thinker on 2026-10-12.
  **One bypass actor: the reservation-sweep GitHub App**
  (`actor_type: Integration`, `bypass_mode: always`), and nobody else
  ([adr-2610161940004937](../../development/decisions/adrs/2610161940004937-spent-reservation-branches-are-deleted.md),
  iss-2610142200389875). The scheduled `reservation-sweep` workflow mints a
  one-hour token for that App and runs `abcd reserve --sweep --apply`, which
  deletes only spent branches, each leased on the tip it judged. Until the App
  exists, the mirror's `actor_id` is the placeholder `RESERVATION_SWEEP_APP_ID`:
  apply it with the App's numeric id, then refresh the mirror from the live
  ruleset as below, which writes the number in.
- `status-protection.json` — deletion and force-push protection for
  `refs/heads/abcd-status/**`, the branches `abcd announce` pushes, one per
  person (itd-2609151838312703, adr-2610150729333337). **No bypass actors.** An
  announcement is added as a fast-forward and a status branch is kept for ever,
  so neither a deletion nor a forced push has a use. It is required, not
  optional: the committed pre-push hook refuses both, and a file-changing push,
  only for a push made through the hooks, and a hosted cloud session runs no
  hooks at all, so there this ruleset is the only refusal on the forge.
  Applied by the person on 2026-10-17 (id 25302453), with
  `gh api -X POST repos/intentdriven/abcd/rulesets --input
  .abcd/work/rulesets/status-protection.json`; no verb of abcd's applies a
  ruleset made by hand (who may change one is below). The
  mirror matched the live ruleset when read on 2026-10-22. Nothing on the forge
  can refuse a push that changes a file on a status branch. GitHub's push rulesets, which restrict file paths, are
  offered for private and internal repositories only, and they target no
  branch: a push rule applies to every push to the repository and its fork
  network, so one cannot be scoped to `abcd-status/`. Branch rulesets restrict
  who may create, update or delete a branch, never which files a push to it
  changes (checked on 2026-10-15 against GitHub's ruleset documentation). The
  second guard is abcd's own reader, built in step 3 of spc-2610150728396006
  (C11): a status commit whose tree is not the empty tree is shown as
  doubtful, with that reason, and never rendered.
- `spotcheck-protection.json` — deletion and force-push protection for
  `refs/heads/abcd-spotcheck`, the spot-check's store (itd-2610301750162657,
  adr-2611251806496719). **No bypass actors**, and no creation rule, since the
  first draw creates the branch. Cycles, items and judgements are added as
  fast-forwards and the branch is kept for ever, so neither a deletion nor a
  forced push has a use; the committed pre-push hook refuses both only for a
  push made through the hooks. It must stand before the first draw on any
  machine. It cannot tell an agent from the person when both push with one
  credential, so it guards against removal and rewriting, never against an
  addition; abcd's reader verifies every cycle it reads, and each machine's
  mark refuses a branch that no longer holds what it last verified. Applied
  on 2026-12-02 (id 28567016), and the mirror matched the live ruleset when
  read that day.
- `no-history-rewriting.json` — force-push protection on every branch except
  those under `dependabot/` and the merge queue's own `gh-readonly-queue/`, at
  any depth (iss-2611040337038931), so the forge refuses a forced push the
  hooks never saw. The exclusions end in `/**/*`, which matches a branch at
  any depth. A pattern ending in `/**` matches one level only, and a dependabot
  or queue branch is two or more levels deep. Dependabot needs its exception to
  rebase its own pull requests. The exceptions go by branch name, not by who
  pushes: this ruleset refuses nobody's force-push to a branch under either
  prefix.
  **No bypass actors.** It has no deletion rule, so a merged branch can
  still be deleted. It also matches the default branch, where
  `main-protection.json` holds the same rule; it names no merge queue, so it
  never changes how a lane merges. Applied on 2026-11-04 (id 26544534);
  exclusions widened on 2026-12-24, and the mirror matched the live ruleset
  when read that day.
- `release-tags.json` — the `v*` release tags: no update, no deletion, no
  force-move, and **no bypass actors**. A release's build provenance is checked
  against the commit its tag names, so a tag that could be moved would let an
  older genuine build pass as a newer release. Creating a tag stays open, so a
  cut still pushes its new tag.
- `no-capital-v-tags.json` — no tag that begins with a capital `V`, and has no
  slash in its name, can be created; **no bypass actors**. Release tags begin
  with a small `v` and GitHub tells the two letters apart, so
  `release-tags.json` does not reach the capital. It has been in force since
  2026-12-25 as ruleset 30498305, and GitHub's copy, read the same day, agreed
  with this file.
- `repo-settings.json` — the repository-object settings, which the rulesets above
  do not cover: a ruleset is not a repository setting, and these live behind
  `GET /repos/{owner}/{repo}`. Three sections, deliberately apart. `managed` is what
  `abcd ahoy remote apply` holds the repository to, the settings baseline at its
  target (the security toggles, the repository's flags, the Actions policy and
  the workflow token). `owed` names the settings the plan or the visibility does
  not offer yet. `observed` is a snapshot of the merge-hygiene settings abcd
  records (`delete_branch_on_merge`, and which merge methods the repository
  allows); of these the apply sets only `delete_branch_on_merge`. The merge
  methods encode a maintainer's workflow rather than a security posture, and a
  verb that drove them would change how the project merges on the strength of a
  default nobody chose. Collapsing the sections would make the file read as a
  promise about settings nothing enforces.
- `abcd-*.json` — a ruleset `abcd ahoy remote apply` created or updated
  (`abcd: default branch`, `abcd: code-owner review`, `abcd: release tags`,
  and for the branches abcd itself writes, all in its one folder `abcd/`
  (dcn-2612021307051685, dcn-2612021307052202), `abcd: spotcheck branch`,
  `abcd: reserve branches` and `abcd: status branches`), written by that verb
  in the same normalised form. Each of the last three blocks deletion and
  forced pushes on its family: `refs/heads/abcd/spotcheck`,
  `refs/heads/abcd/reserve/**` and `refs/heads/abcd/status/**`. The reserve
  ruleset's one bypass is the repository's declared abcd App (`github.app_id`
  in `.abcd/config.json`, here the reservation-sweep App above), which the
  sweep deletes spent reservations with; with none declared the audit lists it
  as owed and the apply leaves it out. `abcd-spotcheck-branch.json`,
  `abcd-reserve-branches.json` and `abcd-status-branches.json` hold what the
  apply writes here; they mirror the forge once the person has run it. The
  rulesets above that are not abcd's were made by hand.

  The hand-made `reservations-protection.json`, `status-protection.json` and
  `spotcheck-protection.json` guard the names abcd's branches had before the
  folder (`abcd-reserved/**`, `abcd-status/**`, `abcd-spotcheck`), which the
  release that made the move still reads. The person deletes each, and its
  mirror here, once the apply has written the abcd: rulesets and the old
  branches are gone: the spot-check and status branches are copied to their
  new names with their history first, and the reservations drain as their
  holds end.

## What a session may change itself

A session may tighten this repository's GitHub settings by hand while
`facilitator.mode`, as origin's default branch holds it, is auto
(dcn-2612251256027518). The grant for that is in
[`.abcd/rules.json`](../../rules.json), read from the same branch. It reaches
this repository's own settings, not an organisation's or an account's, and
only changes that make them stricter. The person alone adds to the grant or
widens it. A session may cut it back or take it out, and an edit it cannot
judge counts as loosening. It reads the grant with the two safeguards
`commands/guard.md` gives. Off auto, and for any other change, the person
acts. In every mode the person's own machine settings and whatever concerns
secrets, spending, visibility or a choice are theirs, and only they change the
committed `.abcd/config.json` (dcn-2612231246173990).

- At present abcd has no means of telling which way a change goes. Until it
  has, only two things count as stricter: a new restriction, and a switch
  known to protect being turned on.
- These count as loosening: whatever is unclear; replacing or removing
  something; adding a permission, access, a bypass, a key, an exclusion or an
  allowed entry; making a rule cover less, or only report; and a change that
  is looser in any part.
- A human keeps every loosening and the undoing of a session's change. However
  strict, a human also keeps anything that could hinder the owner in anything,
  hold up a landing or a security repair, stop a scan or a vulnerability
  report, or might take away somebody's access.
- To make a change, save the full state where it will outlive the session;
  read it again just before writing and stop if it has moved; write; read it
  back. If that read-back is not what was meant, stop, change nothing more and
  tell the person at once, giving the path of the saved state. If it is, bring
  the mirror in this folder up to date in the same change (Refreshing the
  mirrors, below) and tell the person what changed, with that path.
- The shell guard cannot tell which way a change goes, so it may refuse one
  that only tightens. A session never looks for another way to send a refused
  change: it uses a form that only adds a restriction and that the guard does
  not refuse, or else leaves the step to the person (queued with `abcd mode
  queue` while they are away).
- Confirming `abcd ahoy remote apply` is the person's act in every mode,
  because abcd cannot yet tell which way its changes go.

## Refreshing the mirrors

Refresh the rulesets after any settings change (ids: 19969675, 21045110, 24921633, 24933439, 25302453, 26544534, 28567016, 30498305):

```sh
gh api repos/intentdriven/abcd/rulesets/<id> \
  | jq -S '{name, target, enforcement, conditions, bypass_actors, rules}
      | .rules |= map(if .type == "required_status_checks"
          then .parameters.required_status_checks |= sort_by(.context) else . end)'
```

Refresh `repo-settings.json` with the verb that owns it, which rewrites the file
only when its content would change:

```sh
abcd ahoy remote apply
```

Confirming that verb is the person's act. A session that has tightened a
setting by hand under the grant above edits the file by hand instead, and only
a key the file already holds: it sets that key to what GitHub returns on a read
made after the change (`gh api repos/intentdriven/abcd`, and for
`fork_pr_contributor_approval` the `approval_policy` of
`gh api repos/intentdriven/abcd/actions/permissions/fork-pr-contributor-approval`)
and leaves every other byte as it is. Where the file has no key for the
setting, the session leaves the file alone and tells the person that the mirror
is behind.

The automated drift check — the live rulesets diffed against these files —
is itd-92's remit; until it ships, the ruleset mirrors are refreshed by hand in
the same change as the settings edit they record.
