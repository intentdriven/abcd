---
id: adr-2612300139537956
slug: a-fenced-session-asks-and-abcd-outside
status: proposed
date: 2026-12-30
supersedes: null
superseded_by: null
related_intents: [itd-2612261012278427]
related_rfcs: []
related_adrs: [adr-2610222026262980, adr-2610222222326104, adr-2610161621415708]
---

# ADR-2612300139537956: A fenced session asks, and abcd outside it starts, pushes and lands

## Context

A session abcd starts can be held to one project by the operating system's
sandbox, the fence
([itd-2612261012278427](../../intents/planned/itd-2612261012278427-a-session-abcd-starts-can-be-held-to-one.md),
planned in
[spc-2612261243535264](../../specs/open/spc-2612261243535264-a-session-abcd-starts-can-be-held-to-one.md)).
Whatever such a session reads can steer what it writes and what it asks for. It
still has to get agents started and work sent. Starting an agent takes abcd's own
records, sending takes the person's forge login, and checking a branch runs
files that the session can edit: its code, checks, hooks and build files.

Rule 4 of
[adr-2610222026262980](2610222026262980-coordination-between-headless-agents-is.md)
and brief invariant 25 bar a lane abcd launches from starting where the person's
forge login is saved. On 27 December 2026 the product thinker lifted that for the
workers and reviewers of a fenced session, and for sending what those workers
commit
([dcn-2612271250550300](../../../work/decisions/dcn-2612271250550300-on-27-december-2026-the-product-thinker.md)).
The technical facilitator, on auto, then held the lifting to launches that are
themselves fenced
([dcn-2612300100309108](../../../work/decisions/dcn-2612300100309108-a-session-abcd-starts-fenced-keeps-every.md)).

Nothing here is built. No launch abcd starts is wrapped by a fence, and the
start command opens no fenced session. This record says what must hold as they
are built.

## Decision

We will keep, for a fenced session, every act that needs more than its fence on
abcd outside it.

1. **abcd outside starts and sends.** It starts the session's workers and a
   merge's reviewers, each launched fenced, and it pushes and lands. The session
   and its workers ask for these or hand back commits, and are given no way to
   push.
2. **Requests are untrusted.** A request is one of a closed list of kinds, with
   set fields, none of which names a file, a machine or a program. abcd reads it
   as hostile. The commits and the text the session hands out are untrusted too.
3. **abcd itself runs no branch code on this computer outside a fence.** The full
   check before a push runs fenced, and only a pass that abcd keeps itself
   counts.
4. **No fence, no start.** A session started fenced keeps every agent and check
   it starts fenced, whatever the computer's `runner.sandbox.off` says. Where
   that cannot be done the session is not opened, and a launch whose fence fails
   starts nothing.

**Reach.** The rule binds a fenced session and what abcd does for it. It says
nothing about a session started without a fence, or about a build or drain
outside a fenced session. It does not bind what a person runs by hand. A commit
that changes the repository's workflow or action files is held for the person to
push, and a preflight they run by hand for that push runs the branch's code with
no fence: abcd is to tell them to read the commit first. Nor does the rule reach
what the forge runs once a branch arrives.

**No new exemption.** This record lifts no bar. What dcn-2612271250550300 lifts
is the whole of it: the workers and reviewers of a fenced session, and the
sending of those workers' commits. Rule 4 of adr-2610222026262980 and invariant
25 keep their words, and bind as they read, until step 12 of
spc-2612261243535264 amends them.

**What it does not promise.** The fence does not make the work safe: a commit, a
push or a landing can carry a mistake or harm. What can be read inside can leave
for a site the session may reach, or in a commit. A script or build file the
session wrote runs with no fence if a person later runs it outside. The intent's
"Where the Limits Stop" lists what abcd is to tell the person.

**Which steps enforce it.** These are steps of spc-2612261243535264, and none has
built its part.

| Step | What it enforces |
| --- | --- |
| 3 | the session's policy and its fence |
| 5 | a project that chose the fence gets a fenced session or none |
| 6 | the closed kinds of request, each read as hostile |
| 8 | commits brought out from outside, with no git run by abcd in a worktree the session can write |
| 9 | pushing and landing from outside, the full check fenced, a changed workflow or action file held back |
| 10 | workers and reviewers launched fenced, or not at all |
| 12 | the offer turned on once the sandbox is the default, and rule 4 and invariant 25 amended |

Step 9 waits on steps 17, 20 and 21 of the sandbox's spec,
[spc-2610161751056096](../../specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md).
Its step 17, which fences a full check, is not built before
[iss-2612300122521255](../../../work/issues/open/iss-2612300122521255-full-check-cannot-pass-inside-fence.md)
is settled.

## Alternatives Considered

- **Let the session start agents, push and land from inside its fence.** One
  program fewer to write. Rejected: the forge login would have to be inside,
  where whatever steers the session could use it.
- **Let abcd outside run the branch's check and hooks with no fence, as a
  person's preflight does.** Nothing has to pass inside a fence. Rejected: the
  session can edit every file that decides what a check runs.
- **Let a review by the session's own helpers admit a merge.** No second pair to
  start. Rejected: what the session hands out proves nothing about who read what.
- **abcd outside acts on set requests, and whatever it runs of the branch is
  fenced (chosen).**

## Consequences

- A fenced session needs no forge login of its own, so abcd has none to hand it.
- Every push waits for a fenced full check. Where a repository's check cannot
  pass inside the fence, abcd cannot send its work this way, and as things stand
  abcd's own repository is one, until iss-2612300122521255 is settled.
- A change to a workflow or action file costs the person a reading and a push by
  hand.
- A new kind of request, or a field that names a file, a machine or a program,
  widens what a steered session can make abcd do, and is checked against point 2.
- A step that would have abcd run a branch's code with no fence for a fenced
  session contradicts this record and needs a new one.
