# The user's directory is theirs

**The rule.** A user is never surprised by a directory filling with things
they did not make. A tool creates files and directories only in space that was
handed to it — its own machine-scoped home under `~/.abcd.noindex/`, or the tiers of a
checkout the record declares — and never beside the user's projects, in a
parent directory, or anywhere the user did not point it. What it puts in its
own space, it can list and reclaim.

**Why.** A directory is the user's map of their own work: what is there is
what they made, and a folder that fills on its own stops being a map. The
2026-09-06 session that created twenty-two worktrees beside the other projects
of the person who ran it did nothing wrong by isolating — parallel sessions need
separate checkouts — and everything wrong by location; the objection was
not to how many there were, but that a user should never be surprised by a
folder that is suddenly full of things. Twenty-one spent worktrees had already been cleared by
hand five days earlier (iss-2609020721142452). An agent works unattended on
trust, and a surprise in the user's own directory is what spends it.
[adr-2609091248200336](../decisions/adrs/2609091248200336-a-tool-never-creates-directories-in-user.md)
records the ruling; this file carries the stance.

**Bounds.**

- Isolation is not the violation. The checkout is the unit of isolation
  (`AGENTS.md` § Concurrent sessions) and a parallel session needs its own;
  the rule governs where that checkout lands, not whether it exists.
- The checkout is handed over on the record's terms. `.abcd/.work.local/` is
  scratch by declaration and the repository root is not — a file guessed onto
  the root is a `stray_root_docs` finding — and beside the checkout there is no
  declared tier at all.
- A directory the user made by hand is theirs even inside the tool's own
  store: it is listed, never moved, never removed. The store deletes only what
  it can prove it created, the stance embark's destination gate already takes
  ([adr-35](../decisions/adrs/0035-lifeboat-as-coverage-experiment.md)).
- Adjacent, not the same:
  [`durable-state-lives-where-the-platform-says-it-survives`](durable-state-lives-where-the-platform-says-it-survives.md)
  chooses a location by what outlives the platform's lifecycle; this rule
  chooses by whose space it is. A sibling directory survives every platform
  event and still belongs to the user.

**Enforcement.** The write side is the worktree store,
[itd-2609091014076309](../intents/shipped/itd-2609091014076309-session-and-agent-worktrees-live-in-a.md),
which has shipped: `abcd ahoy worktree add` makes a session's or an agent's
worktree under `~/.abcd.noindex/worktrees/<root-sha>/<name>/`, the location
[adr-2610031751065746](../decisions/adrs/2610031751065746-the-worktree-store-lives-under-the.md)
sets, `list` shows that lane, `prune` reclaims a worktree there whose work has
merged and whose tree is clean, and the status board counts the lane's
worktrees. Nothing refuses a worktree made somewhere else, so a session makes
its worktree with the verb rather than by hand. The read side exists too: the
loader refuses a configuration root the caller does not own, and only
`~/.abcd.noindex/trusted-roots` re-admits it. Two parts of the rule are still
applied by hand: a verifier's copy goes outside every working tree, in a
directory of its own under `~/.abcd.noindex/` keyed on the root-commit SHA,
never in the host's shared scratchpad, not even for one turn, and never in
`.abcd/.work.local/scratch/`; the agent makes that directory for itself, with
`mktemp -d` or a plain mkdir that fails if the name exists, never a shared
conventional name, and removes it by its exact path. Anything else an agent
writes to read back goes in such a directory too; only a file for one lane's own
work, such as a commit message, stays in that lane's worktree tier. And a reviewer who sees a
directory appear beside a checkout names it.

**Promotion.** The intent's verbs promote the store half; a check that counts
a repository's worktrees outside the store, and a hazard-registry entry that
makes `abcd guard` refuse a `git worktree add` aimed at a parent directory,
would make the rule checkable and promote it to a discipline.
