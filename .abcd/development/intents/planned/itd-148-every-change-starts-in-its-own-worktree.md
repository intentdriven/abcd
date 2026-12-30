---
id: itd-148
slug: every-change-starts-in-its-own-worktree
spec_id: spc-42
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-118]
blocked_by: [itd-2609091014076309]
related_adrs: [adr-2609091248200336]
severity: major
impact: additive
related_issues: [iss-213, iss-2608230847432285]
---

# Every change starts in its own worktree in abcd's store: an agent's session does not write in the main checkout, and a person still works there

Typed links: `blocked_by` [itd-2609091014076309](../shipped/itd-2609091014076309-session-and-agent-worktrees-live-in-a.md) (the store under the home folder, which owns adding, listing and clearing away worktrees; this intent uses those verbs, so it waits on that intent); `related_adrs` [adr-2609091248200336](../../decisions/adrs/2609091248200336-a-tool-never-creates-directories-in-user.md) (the rule the store enacts). This record was rewritten on 2026-09-29 to the product thinker's rulings (see `## Decisions`); the rewrite **reverses** the scope its 2026-08-26 planning interview gave it, a worktree verb family and a sweep of its own, with worktrees placed inside the primary checkout.

## Press Release

> **abcd keeps every agent's change out of your main checkout: each one, a one-line docs fix included, other sessions running or not, begins in its own worktree in abcd's store under the home folder, and abcd refuses the writes and git commands it can recognise that would change the main checkout instead. You go on working there as before.** A session gets its worktree from the store (itd-2609091014076309), which places it under `~/.abcd.noindex/worktrees/<root-sha>/` and never beside or inside your project; abcd records the entry where every peer session sees it on its next prompt, and seeds the worktree with the protections the main checkout has, the private name-guard layer included, pre-populated to a floor of four categories (home/user paths, machine hostnames, personal email, real surname), each value held on the machine and never committed. A host hook backed by the binary judges the commands and file writes of an agent's session, so a session whose shell folder silently jumps back to the shared tree is stopped at its first recognisable write instead of changing a tree another session is about to move. No agent session gets past it, whatever it declares: a session that coordinates the others plans, hands out work and gets changes merged from its own worktree. Listing the worktrees and clearing away the ones whose work is done are the store's verbs, so there is one place to ask what exists and one way to reclaim it.
>
> "I had two sessions going and asked one for a two-line docs fix, and it just did it, in its own worktree, kept with abcd's other machine state rather than beside my projects, visible to the other session, PR up," said Kira, an open-source project lead running concurrent agents. "When the other session's shell slipped back into my main checkout, abcd stopped its first edit and named the worktree route instead. The main checkout is still mine: I commit there when I want to, and no agent does."

## Why This Matters

The checkout-is-the-unit-of-isolation convention has been carried by vigilance,
and the ledger records vigilance failing safe rather than the setup holding:

- iss-213: several agents in ONE worktree produced a false-green preflight
  spanning two branch switches, and a `git rebase` silently rebased main.
- iss-2608230847432285 (major): per-agent worktrees did not isolate sessions
  whose shell cwd silently reverted to the shared checkout. Two sessions wrote
  into the primary tree believing they were in their worktrees, and only the
  diff-you-did-not-make convention prevented a bad commit. That record asks in
  terms for "whatever makes a session's tree unambiguous rather than
  remembered". The mutation block in the primary checkout is that durable
  form, aimed at the exact failure direction observed.
- The lint gates read the whole working tree, so any foreign work-in-progress
  in a shared checkout fails `make preflight` in both directions; a per-change
  worktree makes a gate's verdict describe the change it gates.
- itd-107 leaves open (its orchestration caveats) whether independent peer
  sessions are kept apart by policy or by per-session worktrees; this intent
  supplies that answer.

Keeping agents out of the primary checkout also gives it a steady role: it is
the copy a person reads and works in (status renders, rules inspection,
browsing), which no agent leaves half-changed.

Per-change worktree cost is negligible in this ecosystem: worktrees share the
object store, and Go's build cache is user-global.

Where the worktree lives is settled elsewhere: a tool never creates directories
in space the user did not hand it (adr-2609091248200336), so a per-change
worktree goes in the machine-scoped store the store intent
(itd-2609091014076309) describes, keyed on the repository's root commit, and
that intent owns the verbs that add, list and clear away worktrees. This intent
is what makes the store the only route for an agent's change: the block in the
primary checkout, the seeding of the protections, and the peer visibility.

## What's In Scope

- **Worktrees come from the store.** This intent adds no verb that creates,
  lists or removes a worktree: the store intent (itd-2609091014076309) owns
  add, list and clean-up, and this intent calls them. Every refusal of the
  block names the store's add verb as the route, and nothing this intent
  writes lands beside or inside the primary checkout.
- **The mutation block**: a host hook (thin caller; the check lives in the
  binary) that refuses an agent session's file writes and git mutations in the
  primary checkout of an abcd-managed repo, naming the worktree route instead.
  The check is git-aware (which checkout a tree is comes from git, wherever it
  sits, never a path prefix) and honest about its rung: hook-level
  interception of the host's file-edit and shell tools is a mitigation that
  catches recognisable writes, not a filesystem guarantee, and where it cannot
  tell what a command writes it does not refuse on this ground. A git-level
  pre-commit backstop in the primary checkout is the second layer, refusing
  there the commit of an agent's session that reached git by a route the host
  hook does not see; it turns no person away.
- **No agent session is exempt, and a person is not blocked.** A session of an
  agent that declares itself anything, coordinator included, or that another
  session appoints, is refused like any other. A person at their own terminal
  keeps the primary checkout: the host hook never sees their commands, and the
  commit backstop does not turn them away. No agent session can write whatever
  switches a person's exemption on: the block judges a command because an
  agent's session runs it, and any switch a later step adds sits where no
  agent session can write it. This stops slips, not a determined agent: abcd
  knows an agent's session by variables in its environment, and the commit
  backstop can be skipped (adr-42).
- **The allow-set, stated explicitly**: writes to the local tier
  (`.abcd/.work.local/`) and other gitignored or untracked paths (build output
  included), reading, fetch and fast-forward of the default branch (what keeps
  the checkout current), and `git worktree` administration are permitted to an
  agent's session in the primary checkout; tracked-file writes and operations
  that move history or the branch are what the block refuses. There is no
  capture carve-out: an agent writes records only in a linked worktree
  (dcn-2612111200395493), so no adoption path is needed. No switch that lets a
  person through sits in the local tier or in any untracked path.
- **Peer visibility as a mechanical duty** (the convention layer): worktree
  entry and exit and record-id mints are recorded such that every peer
  session in the repository sees them at its next hook fire (the
  record-then-inject shape the rules loader already uses; delivery is
  at-next-prompt, not instantaneous). The coordination mechanism — typed
  claims, take or yield or escalate — remains itd-33's; this intent makes
  today's AGENTS.md announce convention mechanical rather than remembered,
  without adding the delivery channel itd-33 deliberately cut.
- **Protection seeding on detection**: a hook fire that finds itself in a
  worktree of an abcd-managed repo whose local tier lacks the name-guard
  layer seeds the pointer to the primary checkout's store, so worktrees the
  host created without abcd get the protection too. abcd-managed repos
  pre-populate the private banlist to the four-category floor above, values
  gathered by one-time setup prompt or from the user-level home, never
  derived silently and never committed.
- **Scaffolded to all abcd-managed repos** via the prepare and ahoy path.

## What's Out of Scope

- **Adding, listing and clearing away worktrees**: the store intent
  (itd-2609091014076309) owns all three. The two refinements this intent's
  2026-08-26 interview ruled for its own sweep — a merge proven by the
  forge's recorded pull-request state or by patch-equivalence where squash
  and rebase merges leave no ancestry, working without a forge; and an
  unmerged worktree inactive for 14 days surfaced with a dossier (dirty
  state first) and removed only on per-item confirmation — are carried to
  that intent's planning interview as input, not built here.
- Post-merge residue mechanics (remote PR branch, local branch, tracking
  ref): itd-118 owns them, and the store's clean-up is what its post-merge
  tidy calls.
- The coordination layer itself (claims, yield, escalation): that is itd-33,
  whose revisit triggers have fired and which owes a SOTA sweep first
  (iss-2608230943533581). This intent adds no delivery channel and no
  agent-to-agent negotiation.
- Session-presence leases for two sessions in ONE checkout
  (iss-2608220750029993): narrowed but not closed by this intent; it stays
  open.
- **Met elsewhere since the 2026-08-26 interview**, so no longer this
  intent's: the guard layer inside a linked worktree (iss-370, resolved by
  itd-150); the AGENTS.md concurrency rule restated by blast radius
  (iss-2608230957104179); push-time gates reading the committed tree through
  the preflight receipt (iss-2608210738378295); and the timestamp id mint for
  every record family (adr-45, iss-2608210737260468).

## Scope Conditions

None stated.

## Acceptance Criteria

> _Rewritten on 2026-09-29 to the product thinker's rulings (`## Decisions`):
> the sweep's two criteria moved to the store intent, and the coordinator's
> criterion was added. The criteria are walked again after the store intent's
> planning interview, before anything is built._

- **Given** an agent's session in the primary checkout of an abcd-managed
  repo, **when** it attempts a tracked-file write, or a git operation that
  moves history or the branch, through a hooked surface, **then** the block
  refuses with a message naming the store's add verb as the route, and
  read-only operations and allow-set writes are untouched.
- **Given** a person at their own terminal in the primary checkout, **when**
  they write or commit there, **then** neither the hook nor the pre-commit
  backstop refuses it; **and given** an agent's session, whatever it
  declares, **when** it does the same, **then** it is refused, and nothing
  that session can write changes that.
- **Given** the store adds a worktree, or a hook fire detects a
  worktree without the guard layer, **when** the session works
  there, **then** the private name-guard layer is active in that worktree,
  pre-populated to at least the four floor categories with values that appear
  in no committed file, **and** the entry is recorded such that every live
  peer session sees it at its next hook fire.
- **Given** a session refused by the block, **when** it takes the route the
  refusal names, **then** its worktree is under `~/.abcd.noindex/worktrees/<root-sha>/`
  and neither the primary checkout nor its parent directory holds anything it
  did not hold before.
- **Given** a record-id mint from any worktree while a peer session is live,
  **when** the mint runs, **then** the family and checkout are recorded for
  peer visibility at next hook fire.
- **Given** a repo where no worktree exists and no peer runs, **when** a
  read-only verb runs in the primary checkout, **then** nothing about its
  behaviour or cost has changed, and no bare invocation acquires a write as
  a side effect of the block or the seeding.

## Decisions

Ruled by the product thinker on 2026-09-29 (interview by orchestrator abcd-23
of autonomous run A; recorded in [dcn-2609290000000007](../../../work/decisions/dcn-2609290000000007-the-product-thinker-answered-twenty-six.md)):

1. **The store under the home folder wins** (adr-2609091248200336): a
   per-change worktree lives in the store, never inside or beside the
   checkout; this record is rewritten to match.
2. **The store intent owns add, list and clean-up** (itd-2609091014076309);
   this intent uses them and builds no worktree verb of its own.
3. **No agent session is exempt** from the write block in the primary
   checkout, and a person keeps a place to work there (ruled 2026-12-26,
   dcn-2612261011397613, replacing the ruling of 29 September that a declared
   coordinator was exempt).
4. **The store intent is planned first**: nothing from the store intent, the
   merged-worktree clean-up included, is built before its planning
   interview. This intent's own wait is not part of the ruling: it follows
   from decision 2, because this intent uses the store's verbs, and is
   carried by its `blocked_by` on the store intent.
5. **The mint-visibility criterion stays, as peer awareness** (ruled 2026-09-30 at the store intent's planning interview): timestamp ids make a clash impossible (adr-45), and the criterion is kept for what a peer learns, not for collision safety.
6. **The block in the shell and in the file tools is delivered whole**
   (decided 2026-12-30 by the technical facilitator on auto,
   [dcn-2612300323471291](../../../work/decisions/dcn-2612300323471291-itd-148-s-block-is-delivered-whole-in.md)): every agent is refused
   as the criteria below state it, whoever else is working in the primary
   checkout. The commit backstop, the seeding, the peer visibility and the
   scaffolding follow (spc-42 `## Delivery`).

## SOTA

Surveyed on 2026-10-23 for the enforcement gap only (the store sibling carries its own prior art); sources, evidence tiers and the local fit risks are in the [security-isolation SOTA note](../../research/notes/2026-10-23-security-isolation-sota.md).

- **The host now enforces worktree isolation itself with four checks, for a session already in a worktree**: edits targeting the main checkout, a command whose working directory resolves there or cannot be verified, git redirected by `-C`, `--git-dir`, `GIT_DIR`, `GIT_WORK_TREE` or a `cd`, and any command text it cannot parse ("You can't turn this check off"). The checks run "while a session is isolated in a worktree" and protect the main checkout from that session; a session started in the primary checkout, this intent's case, gets none of them, so they cannot replace the native block there (Claude Code worktrees).
- **It states the same limit this intent states**: "None of them tracks which files a shell command writes, so a command that writes into the main checkout without running git there, such as `cp` or a shell redirect, isn't refused" (same page).
- **The host's worktrees live inside the checkout** (`.claude/worktrees/<name>/`), against adr-2609091248200336; `${CLAUDE_PROJECT_DIR}` stays at the main checkout in hooks while the hook's `cwd` follows the worktree (same page).
- **A `PreToolUse` hook can refuse with a reason, and "staying silent doesn't approve it"**; a hook that fails or times out lets the action proceed by default, and `onFailure: "block"` on a command or HTTP hook (host v2.1.295 or later) makes it block instead, the fail-closed setting for the native block's hook seam (Claude Code hooks).
- **The host itself writes into the main checkout from a worktree session**: a standing approval ("Yes, and don't ask again") is saved to the main checkout's `.claude/settings.local.json`, so it applies in every worktree and survives the worktree's removal (Claude Code worktrees). That write is not a tool call, so no hook sees it; the allow-set names it, or the record states it as a known exception.
- **The git backstop's reach is as drafted**: `pre-commit` and `pre-merge-commit` "can be bypassed with the `--no-verify` option" (githooks).
- **An OS-level immutable flag exists and is the wrong tool**: `chflags uchg` stops git's own fast-forward and the allow-set with it (chflags(1)).
- **No field precedent for a declared coordinator**; the closest shape is a renewed lease with an expiry and a fencing token, from the 2026-10-17 coordination note.

**Path 2: build the block natively, shaped to the host's four checks and stating what they miss**, with the hook as the seam so a host check can replace a native one at a time. No agent session is exempt (dcn-2612261011397613), so there is no declaration to hold. The independent fit-challenge is still owed before the build.

## Open Questions

- **How is a person let through, and what stops an agent's session from
  letting itself through?** **Resolved** on 2026-12-26
  (dcn-2612261011397613): no agent session gets past the block, so there is
  nothing for one to declare. A person needs no switch: the block judges a
  command because an agent's session runs it, and a person's terminal runs no
  host hook. The commit backstop, not yet built, judges by the same
  environment markers the record writers read.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## References

- Resolved by shipping: iss-2608230847432285, iss-213. The three others
  this list once named (iss-370, iss-2608230957104179, iss-2608210738378295)
  were resolved by other changes (see Out of Scope).
- The store this intent is blocked by: itd-2609091014076309, and the rule it
  enacts, adr-2609091248200336.
- Adjacent intents: itd-118 (merged work leaves no residue: consumed),
  itd-33 (coordination mechanism: this intent carries only the
  record-then-inject visibility duty), itd-115 (merge without churn),
  itd-107 (dispatches subagents into per-worktree isolation and asks the
  independent-peers question this intent answers).
- Sequencing: adr-45 ruling 3 and iss-2608210737260468 (the timestamp mint,
  since landed), with the collision recurrence iss-2608221126066632 and the
  wontfix sibling iss-2608220150157512.
- Host prior art: the Claude Code harness's own worktree isolation
  (per-session worktrees inside the checkout, base-ref policy). This intent
  is the host-agnostic, abcd-owned form of that behaviour, with the worktree
  in the store rather than inside the checkout.
