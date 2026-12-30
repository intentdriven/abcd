---
id: spc-42
slug: every-change-starts-in-its-own-worktree
intent: itd-148
---
# every-change-starts-in-its-own-worktree-the-primary-checkout

## Summary

Delivers itd-148: no agent's session writes in the primary checkout of an
abcd-managed repo, and every change an agent makes starts in a worktree the
store under the home folder holds (itd-2609091014076309,
adr-2609091248200336). A person keeps the primary checkout to work in. All
behaviour lives in the transport-agnostic core; the CLI and the plugin
markdown surface are thin front doors, and the enforcement hooks are thin
callers into the binary.

**Rewritten on 2026-09-29 to the product thinker's rulings** (itd-148
`## Decisions`). This spec no longer mints `abcd worktree new <slug>` or
`abcd worktree sweep`, and it no longer composes a sweep of its own: the
store intent owns adding, listing and clearing away worktrees, and this spec
calls those verbs. It **reverses** the scope of the 2026-08-26 planning
interview in exactly that respect; the block, the allow-set, the seeding and
the peer visibility stand.

**Rewritten on 2026-12-30 to dcn-2612261011397613**: no agent's session is
exempt, whatever it declares, so the declared coordinator of the earlier text
is gone, and with it the capture carve-out.

## Blocked on

Nothing. The store intent (itd-2609091014076309) has shipped, with the verbs
that add, list and clear away worktrees.

## Scope

1. **Core package** (`internal/core`): tree classification (primary vs
   worktree, resolved from the tree's git entry, never a path prefix), the
   judgement of an agent's command in the primary checkout, and the visibility
   ledger. Worktree creation, listing and removal are the store's, not this
   package's.
2. **Verb**: the hook entry point, a `check` sub-verb beside the store's
   worktree verbs (its final name follows the store's naming, one of that
   intent's open questions); the exit code carries the block verdict. It
   performs zero writes.
3. **Hooks**: the pre-tool-use hook routes the host's file-edit and shell
   tools through the check; a git pre-commit backstop installed in the primary
   checkout via the ahoy defaults refuses an agent session's commit there.
   Neither turns a person away.
4. **Scaffolding**: the prepare/ahoy path installs the hooks and the
   pre-populated private banlist floor into abcd-managed repos.
5. **Record changes**: resolution of iss-213 and iss-2608230847432285 in the
   shipping changes. The three other issues this spec once bundled
   (iss-370, iss-2608230957104179, iss-2608210738378295) were resolved by
   other changes.

## Approach, by acceptance criterion

**AC 1 — the mutation block with allow-set.** The check receives the tool
input (working folder, file path or command) and answers allow or refuse. It
refuses only when the tree the write lands in is the primary checkout of an
abcd-managed repo AND the write changes a tracked file or the command moves
history or the branch. The allow-set is explicit: reading, gitignored and
untracked paths, `.abcd/.work.local/`, fetch and fast-forward of the default
branch, and `git worktree` administration. A command that names another tree,
by `-C` or an absolute path, is judged in that tree, and one whose target the
check cannot tell is not refused on this ground. Shell interception is command
parsing at the guard's rung, stated as mitigation, not filesystem guarantee.
The refusal names the store's add verb. Tests: table-driven check tests per
allow and refuse case, and the hook wiring.

**AC 2 — a person works there, an agent does not.** The host hook runs only
for an agent's session, so a person's command never reaches the check, and no
switch exists for an agent to set. The commit backstop refuses on the
environment markers the record writers read (`AgentSessionMarkers`), and
allows a commit with none. No agent session is exempt at either layer.

**AC 3 — guard seeding and peer visibility on entry.** Seeding runs on
detection, not only creation: any hook fire that finds itself in a worktree
of an abcd-managed repo whose local tier lacks the name-guard layer seeds the
pointer to the primary checkout's store. The floor's four categories
(home/user paths, machine hostnames, personal email, real surname) are
populated by one-time setup prompt or from the user-level home; values are
machine-local, never derived silently, never committed. Entry/exit events
append to a visibility ledger in the primary checkout's local tier;
peer-session hook fires inject unseen entries (the record-then-inject shape
the rules loader already uses). Delivery is at-next-prompt by design.

**AC 4 — the route lands in the store.** The refusal's route is the store's
add verb; a test follows it from a refused write and asserts the worktree is
under the store and nothing new sits in or beside the primary checkout.

**AC 5 — mint visibility.** Record-id mints append a family-and-checkout
event to the same visibility ledger, injected to peers at next hook fire
(kept or dropped at the walk named under Blocked on; see itd-148's open
questions).

**AC 6 — zero cost when idle.** The check and bare verbs stay zero-write. A
repo with no worktrees and no peers takes one tree-classification stat call
in the hook path and nothing else. Read-only verbs are untouched by
construction (the block sits on write paths only), verified by tests
asserting no writes from bare invocations.

## Out of scope

Adding, listing and clearing away worktrees (the store intent,
itd-2609091014076309, including the merge proof and the abandoned-worktree
dossier this spec once carried), coordination claims (itd-33), post-merge
remote/branch residue mechanics (itd-118), presence leases
(iss-2608220750029993).

## Delivery

The rewriting that dcn-2612261011397613 asked for came before any code, on
2026-12-30. The criteria above state what is decided for the whole intent. The
landings, each preflight-clean with tests watched fail first:

1. The block in the shell and in the host's file tools, with what was planned as
   landing 2, delivered as one
   landing (dcn-2612300323471291): every agent's session and sub-agent is refused, in
   the primary checkout of an abcd-managed repo, a tracked-file write and a git
   command that moves history or the branch, whoever else is working there, as
   criterion 1 states it and dcn-2612261011397613 settles it. It settles iss-213
   and iss-2608230847432285. It also refuses a person who works with one agent
   and no worktree:
   - committing in the primary checkout, the first commit after installing abcd
     into a repository that already has history included;
   - creating or switching a branch there, and switching back to the default
     branch;
   - editing a tracked file by a shell redirection, `sed -i`, `rm`, `mv` or `cp`;
   - `git stash`, `git restore`, `git reset --hard`, and a pull on a branch
     other than the default;
   - a hosted or scheduled agent session whose only checkout is the clone.
2. Delivered with landing 1.
3. The commit backstop.
4. Seeding and the visibility ledger.
5. Scaffolding through prepare and ahoy.

## State of the build

**Landings 1 and 2 built, as one.** The guard hook refuses an agent's shell
command or file tool call that writes a tracked file, and an agent's git command
that moves history or the branch, in the primary checkout of a repository holding
`.abcd/`, for a session and its sub-agents alike; a person's terminal runs no
hook. The judgement is the hook's own, with no separate `check` sub-verb. In
place beside it: the record writers refuse an agent in a primary checkout, the
file tools refuse a record there, and any write outside the local tier in one
that two live sessions share. Both issues this intent carries are resolved, each
by a test that plays its report.

Not yet built: landings 3 to 5; the test that follows the refusal to the store
and checks nothing new sits in or beside the checkout (criterion 4); and the
check that bare verbs gained no write and no cost (criterion 6). The block reads
the writers the guard lists, so a program that writes files its command line
does not name (a formatter, a generator, a build, an interpreter) passes, as
does a commit such a program makes, and so does a command whose directory or
target the line does not fix.
