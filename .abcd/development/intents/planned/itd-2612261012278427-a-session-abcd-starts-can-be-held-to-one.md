---
id: itd-2612261012278427
slug: a-session-abcd-starts-can-be-held-to-one
spec_id: spc-2612261243535264
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2611251725203320, itd-2610161621364075]
related_intents: [itd-2610161710316538, itd-2610170634394993, itd-148]
related_adrs: [adr-2610161621415708, adr-2610222026262980, adr-2610222222326104, adr-42]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A session abcd starts can be held to one repository

Typed links: `builds_on` [itd-2611251725203320](itd-2611251725203320-one-abcd-command-starts-a-session-on.md) (start) and [itd-2610161621364075](itd-2610161621364075-a-person-who-leaves-abcd-to-run-on-its.md) (the sandbox, spec [spc-2610161751056096](../../specs/open/spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md)); `related_intents` [itd-2610161710316538](../drafts/itd-2610161710316538-when-abcd-drives-a-drain-or-a-build-from.md) (isolation reports), [itd-2610170634394993](itd-2610170634394993-several-headless-agents-work-one.md) (coordination) and [itd-148](itd-148-every-change-starts-in-its-own-worktree.md) (the main copy's block); `related_adrs` [adr-2610161621415708](../../decisions/adrs/2610161621415708-abcd-s-command-guard-steers-agents-an-os.md) (sandbox, proposed), [adr-2610222026262980](../../decisions/adrs/2610222026262980-coordination-between-headless-agents-is.md) (coordination), [adr-2610222222326104](../../decisions/adrs/2610222222326104-abcd-drives-agents-with-no-host-session.md) (abcd starting agents) and [adr-42](../../decisions/adrs/0042-guard-parse-layer-is-a-mistake-filter.md) (the guard is no boundary).

## Press Release

> **A session you start through abcd can be fenced to one project by your computer's operating system.** abcd asks you once per project and remembers; you may change it. The fenced session writes in its own folder of the project's work and a few listed places, never the main copy. It reaches a short list of websites plus yours, or all if you set that. It plans, questions you and shares out work. A helper, an agent the session starts for itself, stays inside the same limits. A worker is one abcd starts from outside when asked, with tighter limits for its job. abcd also sends work to the shared copy and adds it to the project. Unless your technical facilitator is on auto, you first agree to a number of workers. You are told what stays open: the session can still write harmful work, and whatever it reads, its model login included, can leave for a site it may reach. A project that chose the fence gets no session without it.
>
> "One session plans, and I answer it now and then," said Maya, an autonomous-development practitioner. "A careless command there has far less of my home folder to hit. abcd told me what is still open, so I read what gets added."

## Why This Matters

The sandbox abcd plans is for agents its runner starts, and leaves out a session a person drives. [dcn-2612170903281180](../../../work/decisions/dcn-2612170903281180-abcd-s-sandbox-fence-covers-only-the.md) says why: abcd cannot put limits on a process something else started, so a host session's sub-agent rests on the host's sandbox for shell commands. It records a home-folder loss that way on 17 December. When abcd does the starting, the whole process tree is born inside limits, file tools, servers and hooks included.

A fenced session is one coordinator among any number. The work has to survive losing it: claims live on the shared remote ([coordination-lives-on-the-shared-remote](../../principles/coordination-lives-on-the-shared-remote.md)), where a person or a session on another computer can take them up. It gets no exemption from itd-148's block ([dcn-2612261011397613](../../../work/decisions/dcn-2612261011397613-only-a-human-being-gets-past-itd-148-s.md)).

## Inside and Outside

- **Writes.** The one folder that holds the session's worktrees, those it asks for later among them, the folders abcd names, and a few places the sandbox always allows, some under the home folder. No worker's worktree, and nothing in the main copy, tracked or not. Only the abcd outside brings the main copy forward. Its commits go to a separate git folder, the arrangement step 4 of the sandbox spec makes for a launched agent.
- **Requests, a closed list.** Reading the shared records and where pull requests and checks stand; reserving, renewing and releasing; a new worktree; a new worker; a review; a push; opening a pull request; a landing; a web search, where abcd holds a key for one. Each is a form of set fields, none letting the asker pick a path, host or command. The session writes a pull request's title and body, and abcd checks both before anyone else can read them. Each request is numbered, they are taken one at a time, and requests and workers have a ceiling.
- **Websites.** By default the sandbox's short list and the person's own additions. A setting opens all of them. With a key for Brave's search in place, the session can use that service too: abcd holds the key and makes the call.
- **Terminal.** abcd creates a separate terminal for the session and relays it to and from the window the person types in, whose own terminal stays with abcd. From inside, no terminal opens by its device path and no new one can be made; `/dev/tty` still opens, and is the session's own. From what the session prints, abcd strips anything that would set or read the clipboard.
- **Login.** Each fenced project has a profile folder of its own, used by its fenced sessions and the workers they ask for and by nothing else, so the person puts one login there for each project.
- **Workers.** With the technical facilitator off auto, abcd asks as the session opens for a single yes to a stated count; on auto it asks nothing. abcd ships a ceiling that holds either way, shown at the start. With the person away, auto still allows new workers below it; without auto, only what an earlier yes covered starts. A saved forge login on the computer does not stop a worker starting, whether you are sitting there or gone (decision 26). The two reviewers abcd starts for a landing on auto are workers in this and every other count. Workers cannot push or read the forge login. abcd brings what a worker commits to its branch in the main copy. Every worker, reviewer and check that a fenced session starts is fenced too, whatever the computer's sandbox switch says, and where abcd cannot fence them it opens no session (decision 28).
- **Choices.** Fence answer, website settings and ceiling sit among the person's own settings, project by project, outside the repository.
- **If the outside part dies.** No reply comes back, so only the records can show whether the last request took effect; its workers stop too. Nothing is promised about the session itself.
- **Landing.** On this computer, abcd runs what the branch holds (its code, checks, hooks and build files) only under limits. The full check is fenced too, following the sandbox spec's ruling on question (g) for drives, and abcd trusts a pass only from a place closed to the session. The push starts in a worktree abcd makes for itself, and git run outside obeys nothing the session wrote. On auto a merge also waits for two reviews that abcd gets itself. A worker's commits take this same road, under your saved forge login, at the computer or away from it (decision 27). abcd has no say over what the forge runs once a branch arrives. A commit that alters the repository's workflow or action files therefore stays on this computer, marked as unchecked and with the reason given, until the person pushes it by hand.
- **Steered text.** What the session puts in a record can become a worker's instructions. That worker is fenced too and runs on the same project's profile, so whatever the two hand each other stays with one project and behind a fence; its commits leave only the way the session's do.

## Where the Limits Stop

abcd tells the person each of these when they choose. The three about ports come from dcn-2612261317439293: the product thinker accepted the first two there, and the third on 2026-12-27 (dcn-2612271250550300).

- The work is not made safe: commits, pushes and landings can carry mistakes or harm.
- Whatever starts serving on this computer after the fence is up can be reached from inside, and if it passes traffic on, the website list no longer holds.
- A test running inside may hold a port open that another computer nearby can connect to, where your firewall allows that.
- Should you later aim a program of yours at a port missing from abcd's list, the one answering may already be a fenced launch.
- Whatever can be read inside can be sent to an allowed site or written into a commit, the model login among them. That takes in the main copy's whole git store (all its branches and stashes, and commits never pushed, from every worktree) and other keys in your shell's environment, such as a cloud or package registry key. abcd keeps its search key outside; a copy of that key left where the session can read is not covered.
- Opening every website removes the limit on where it goes, and each such start says so.
- The forge login is kept out only this far. Forge token variables are removed from the session's environment, and the stores on the sandbox's deny list are closed. A login stored in the git configuration of the repository stops the fenced start, and abcd says where it is. A login kept somewhere else that can be read is not covered.
- Files that steer a later session (the host's settings and hooks, its lists of servers, agents and commands) are closed to writes from inside. `CLAUDE.md` and `AGENTS.md` are not among them: a session can write them from inside, and review covers them as project text. A script or build file they call can, as can the rest of the worktree, a planted repository included; running it, or git there, outside later is unfenced.
- For the same reason git in the session stops with an error at any merge or rebase that would alter one of those files. A worktree asked for once the change is on the default branch has it already; a project with submodules needs a new session for that.
- Servers can also be named in the state file the host keeps in the profile. abcd's start ignores those; whether a hand-started session would load them is not measured.
- Asking for a landing brings no added human review. On auto, abcd arms the merge only once a code reviewer and a security reviewer, each started by abcd outside the session and unable to write what it reads, have passed that very head. A review the session's helpers did counts for nothing there. No person reads the change, and the two reviewers read what the session wrote and sign in on the profile folder it shares, so what it puts in either may bear on their verdict.
- The check before a push is the branch's own, which the session can change until it checks nothing. A push hook of the repository's own does not run.
- Workflows already on the forge run the pushed branch's code with whatever the repository gives them, on a runner that may be your own computer.
- A pull request carries the session's words under your name.
- With a forge login saved on this computer, work that nobody present has watched can be published under it.
- Only your away record makes you away. Leave without setting it and abcd counts you as here, and whatever you allowed only for your presence carries on.
- A commit abcd keeps back for you to send has not been through the whole check. Read it first: a preflight of it, which your push hook will ask for, runs the branch's files with no fence.
- A project's fenced sessions and the workers they ask for share one profile folder. Login, history, transcripts and the host's shell snapshots pass among them, so a session can leave something there for its worker, and a worker for that session while it still runs, or a later one, either of which may reach sites the worker cannot.
- A program that breaks away from the session's process group is not ended with it. It stays fenced, with no usable terminal.
- Copying to your clipboard from inside by a terminal sequence does not work; select the text in the window. Nobody has yet tried whether a program inside can get at the clipboard some other way. Other sequences still get through: they can retitle the window, raise a notification, or show a link that leads somewhere its words do not say.
- Where abcd cannot close the folders the sandbox itself leaves writable, every fenced launch shares them.
- The sandbox runtime on its own allows reading anywhere; only abcd's read rules hide other projects.

## Mechanism

We expect careless acts to stop at limits laid on every process under the session, and coordination to work, since what needs more fits a short list. Shown wrong if the host cannot be worked at from inside, a forbidden write or read succeeds from inside, abcd runs code from the branch unfenced on this computer, or a day's coordinating needs the limits off.

## SOTA

The survey behind [itd-2610161621364075](itd-2610161621364075-a-person-who-leaves-abcd-to-run-on-its.md) covers the fences; what is added here is which of them suits a session a person works at.

- The host's own sandbox (mature) holds shell commands and leaves file tools, servers and hooks outside.
- The sandbox runtime (a research preview) holds the whole process tree.
- A container or virtual machine round the session (mature) is stronger and heavier, and needs the model login inside too.

Path 1: adopt the runtime behind the sandbox's seam, with rules of abcd's own and a terminal abcd makes.

## Scope Conditions

- Sessions begun with abcd's start command, and all that runs under them. <!-- cond: cond-2612261243537732 -->
- Claude Code, the one host that command starts today. <!-- cond: cond-2612261243531692 -->
- macOS, and Linux only after sessions get a fence of their own there, planned and then built; the host's screen was tried on macOS alone, with no login. <!-- cond: cond-2612261243537886 -->
- A person's own computer, not a cloud session. <!-- cond: cond-2612261243534581 -->
- One repository to a session. <!-- cond: cond-2612261243534459 -->

## Acceptance Criteria

Signed off on 2026-12-26. The product thinker saw 1 to 10, and what 18 says of workers, each as a story; the technical facilitator, being on auto, accepted what that leaves.

Seen by the person:

- **Given** a project with no remembered answer, **when** the person runs the start command, **then** abcd asks whether to fence it, once, and later starts there do not ask.
- **Given** a remembered answer, **when** the person changes it with abcd, **then** later starts follow the new one; **given** it is unfenced, the session starts as itd-2611251725203320 describes and no line calls it confined.
- **Given** a fenced project, **when** the session is about to open, **then** abcd has printed every place it may write, the sandbox's own included, the sites it may reach, the ceiling on workers, and each point under Where the Limits Stop.
- **Given** the every-website setting is off, **when** the session reaches out, **then** only the short list, the person's additions and, with a Brave key set up, that search service answer; **given** it is on, any site does, and every start says what that opens.
- **Given** the technical facilitator is off auto, **when** a fenced session opens, **then** abcd asks one yes naming a number of workers and starts no more; on auto it asks nothing; in both, the ceiling holds and is shown.
- **Given** the person is away, **when** a worker is asked for, **then** on auto it starts below the ceiling, and otherwise one that no earlier yes covers is refused. (With a saved forge login on the computer such a start departs from a standing rule; the product thinker allowed it on 2026-12-27, decision 26.)
- **Given** the open session, **when** the person types and resizes the window, **then** the host's screen follows, and reading or writing another terminal, or injecting input into its own, is refused.
- **Given** a computer where the sandbox cannot start, **when** the project's answer is fenced, **then** abcd gives the reason and opens nothing; when it is unfenced, the session starts as now.
- **Given** a profile with no login in its folder, **when** a fenced start is asked for, **then** it refuses and prints a step that puts one there, not in the keychain.
- **Given** a fenced session that dies part way, **when** someone else takes over, **then** each claim it made can be read from the shared remote.

Technical:

- **Given** the short proving launch, **when** a fenced start runs it, **then** it uses this session's own read and write lists and is seen refused a write to the main copy and a read of a denied store.
- **Given** the session or anything under it, **when** it writes a place not printed, the main copy or another worktree among them, or reads another project or a store on the deny list under Reads in spc-2610161751056096, **then** the operating system refuses.
- **Given** a host settings file, server list, hook, agent or command file in the worktree or profile, **when** it is written from inside, **then** the write is refused, and nothing a fenced session or a repository holds widens the next one's limits.
- **Given** a forge token variable set in the person's shell, **when** the session opens, **then** it is absent inside; **given** a login in the repository's git settings, **then** the start refuses, naming the place and not the login.
- **Given** a request of an unlisted kind or with an extra field, **when** abcd reads it, **then** it is refused; **given** a number already answered, the first answer is returned and nothing is done.
- **Given** a worker, **when** abcd starts it, **then** abcd derives its limits, no wider than any worker's, with no means to push or to read the forge login.
- **Given** a landing request, **when** abcd holds no pass from a place closed to the session, **then** the check runs fenced first, and nothing from the branch runs outside.
- **Given** the outside part has died, **when** a request's deadline passes, **then** the command waiting inside says its outcome is unknown, and no worker it started is still running.

## Evidence

Read on 2026-12-26.

- [Sandbox environments](https://code.claude.com/docs/en/sandbox-environments): the built-in sandbox restricts shell commands, while the sandbox runtime wraps the whole process. Readable data can still get out over the network.
- [Sandboxing](https://code.claude.com/docs/en/sandboxing): off until turned on, and no security boundary.
- [sandbox-runtime](https://github.com/anthropics/sandbox-runtime): writes and network refused unless allowed, reads allowed unless refused.

A trial the same day on macOS 27.3.1 (node 25.1.0, srt 0.0.79) drove a full-screen stand-in, with no agent or model. By default the runtime refused raw keyboard input, which the host needs.

Later that day Claude Code 2.1.358 ran inside the same runtime, on a throwaway profile, with no login and no prompt. At the default its first screen drew, but keys did not arrive one by one. With a set-up of abcd's own, put in through the runtime's library, arrow keys, the redraw on resizing and the interrupt key worked, and the stand-in was refused another terminal to read or write, input pushed into its own, and a new terminal.

abcd's rule was then set so that no terminal opens by its device name, the session's own included, and run again that day: the host's first screen worked on a terminal made by a stand-in for abcd. A stand-in program that had detached from the session and stayed alive after its first process got end-of-input on reading, was denied writing, and was denied reopening the device by its name. Under the same rule `/dev/tty` opened.

Still untried: signing in and one true exchange, helpers, whether the host's shell tool wants a terminal of its own, and Linux.

## Owed at Planning

- Still to try: the host signed in and answering from inside the limits. The spec's first step does it, and the rest depends on the result.
- The spec settles the others raised here: commits from a running session, the load gate for runs inside, how every website opens, who makes the search call, and the launch kind a session needs.

## Open Questions

_None open; the four first raised here are settled under Decisions (2026-12-26), and the two on starting a worker and sending its commits under decisions 26 and 27._

## Where Other Records Would Move

This record changes none of them.

- dcn-2612170903281180: the sandbox's roles gain a session and its helpers.
- itd-2610161621364075 keeps person-driven sessions out of its scope, decisions 1 and 4 there assign it to part B, its decision 3 keeps the coordinator rule, which dcn-2612261011397613 has since replaced, it turns its sandbox off for a whole computer where this choice is per project, and it does not mention the pairing.
- adr-2610161621415708 leaves unconfined whatever the person's session runs.
- spc-2610161751056096, in its summary and step 10's tests, keeps the start command's proving launch unfenced.
- itd-2610161710316538 says abcd cannot fence a session the person drives.
- itd-2611251725203320 has the session replace the abcd process, which here stays as parent; its printed login step would use the keychain; it passes forge token variables on; and it starts on one profile, where a fenced session has its project's own.
- adr-2610222222326104 makes a typed yes with a cap good for a single drive. This needs it to reach over a session, with auto taking its place; the build's change amends the ADR. AGENTS.md names one exception to host delegation; this adds another.
- Where the person's forge login is on the computer, invariant 25 of the brief, and the fourth rule of adr-2610222026262980 behind it, bar both starting a session's workers and reviewers and sending a worker's commits under that login, whether or not the person is at hand. dcn-2612271250550300 allows both for a fenced session, so the build's change amends the two that far and no further. It also says how dcn-2612081019379088 and dcn-2610230710469123 fit together for these workers, and leaves both as written. This record itself amends nothing.
- The host list of dcn-2610222041427241 was settled for launched agents; a session's can be opened wider.
- `abcd land` runs `make preflight` with no fence. It stays as it is; a session's push and landing take a path of their own.
- [itd-2612231258056955](itd-2612231258056955-a-review-counts-only-when-abcd-can-trace.md), with [spc-2612231439181841](../../specs/open/spc-2612231439181841-a-review-counts-only-when-abcd-can-trace.md) and [adr-2612231300046742](../../decisions/adrs/2612231300046742-only-a-traced-review-lets-a-change-merge.md), lets a merge on auto rest only on reviews abcd can trace to their runs. The reviewers abcd starts for a session are runs it started itself, so the two fit whichever is built first.
- [dcn-2612170910000611](../../../work/decisions/dcn-2612170910000611-agent-work-a-session-hands-off-reviews.md) with iss-235, already intends a single command for reviewing a branch, under which abcd itself starts both reviewers and records their pass. This plan keeps to that ruling, so that command and a session's landing request rest on shared code (decision 25).

## Decisions

1. The product thinker, 2026-12-26: filing this draft is approved.
2. The product thinker, 2026-12-26: wants one feature made of this and itd-2610161621364075, in planning and in the build.
3. The product thinker, 2026-12-26: websites are as Inside and Outside says: a default list with their own additions, the whole web by setting, and Brave's search service where they hold a key.
4. The product thinker, 2026-12-26: the fence is offered once a project, and the answer kept until changed.
5. The product thinker, 2026-12-26: a fence that cannot go up stops only a project that chose it.
6. The product thinker, 2026-12-26: off auto, one agreement to a number of workers; on auto, none asked, the technical facilitator answering for them.

The technical facilitator took the rest on 2026-12-26, on auto.

7. No `blocked_by`: `builds_on` stays, and this intent's spec says, step by step, what it waits on in the sandbox's, which is partly built.
8. Sign-in: the login file is put in the folder of the project's session profile by the person, once for each project, and the keychain stays closed. The rulings that say so (the spec's question (f), its step 18 and step 24; dcn-2612160349369092 too) speak of drives, so this goes further; what the start prints must change with it; if the program cannot sign in that way, question (f) returns to the product thinker. Reason: it keeps the keychain out of every launch.
9. The start command's process stays as parent, holds the person's terminal, and takes requests through a folder made for the one session, read as untrusted. Reason: by default the runtime lets nothing inside open a Unix socket.
10. The session writes only as Inside and Outside says; the spec names each folder. Reason: anything wider reaches workers or the main copy.
11. abcd runs no code from the branch unfenced. A preflight the person runs by hand on a held commit is outside this, and they are told to read the commit first. Reason: the session can edit every file that decides what a check runs.
12. abcd gives the session a terminal of its own and relays it to the person's. Under the session's rules, opening or creating a terminal by its device path fails. Reason: the host has to read keys, and a program left behind must not keep the person's window. Replaces the two earlier forms of this decision.
13. The choices are held outside the repository, where the spec already puts added hosts: what is confined must not set its own bounds.
14. Auto drops the question and keeps the ceiling.
15. abcd calls the search service itself and keeps the key outside; the service's address is on the session's list too. Reason: a key that never goes in cannot be sent out.
16. Each start with the whole web open says so: nothing then bounds a leak.
17. While the person is away, auto allows new workers, as dcn-2612081019379088 expects; without it, only what was agreed. The product thinker signed this as criterion 6. Where the person's login is on the computer it goes against adr-2610222026262980 (rule 4) and invariant 25 of the brief, which bar such a start with the person there too; decision 26 settles both cases.
18. abcd outside pushes and lands with the saved forge login. The session's own commits go out in the person's absence too, being the work of their own session (dcn-2610230710469123). A worker's commits were to stay on this computer in the person's absence unless the product thinker allowed sending them; decision 27 does, so they go out too.

Sign-off, 2026-12-26:

19. Signed off by the product thinker: what decisions 3 to 6 record, criteria one through ten, the part of 18 about workers, and the Press Release unchanged.
20. The technical facilitator, on auto, accepts 11 to 17 and the other half of 18.
21. The technical facilitator, on auto, 2026-12-26: abcd ships a ceiling of four workers, which a person may raise. Reason: the machine's load gate already admits few test runs at a time.
22. The technical facilitator, on auto, 2026-12-26, takes the spec's choices: a web search on the closed list of requests, all websites through a callback given to the runtime's library, no pinned runtime release, and no push before the check has passed.
23. The technical facilitator, on auto, 2026-12-26, after review: each project's fenced sessions have a profile of their own; a session's push and landing take a path beside `abcd land`, with the sandbox spec's commit check and signing; a change to the forge's workflows or actions is left for the person to send; and opening a pull request joins the requests.
24. The technical facilitator, on auto, 2026-12-26, after a second review: workers of a fenced session sign in and keep their state in that project's session profile, apart from any drive; a commit held back is handed over as unchecked, and no receipt in a session's or its workers' worktrees counts anywhere; the relay stops clipboard sequences; the session's worktrees sit together in a folder the fence opens as it goes up. Reasons: each closes a way past the fence or a promise it could not keep.
25. The technical facilitator, on auto, 2026-12-26: when a session on auto asks for a landing or a review, abcd starts the code reviewer and the security reviewer itself, through its runner, fenced, reading only, at the exact head. It keeps their runs and writes the receipt, and copies none from a session's worktree. A review joins the requests. Reason: a fenced session cannot write where abcd keeps the runs it trusts, and what the session hands out proves nothing. It works under today's merge gate and under the one planned in itd-2612231258056955. Here dcn-2612170910000611 governs. Reviewing a branch ahead of its landing is to exist once in abcd's core, both the starting of the two reviewers and the record of their pass. The build loop does both today for every lane it runs, so neither step 10 of the spec nor the command of iss-235 writes them anew: the one built sooner adapts the loop's code to a branch with no run behind it, and the other reuses that. Lane reviews inside a build stay as they are. As the ruling has it, none of this precedes the sandbox. What the review command will be called is still for the product thinker; a session asks by sending a request and types no command, so the open name holds nothing up here.

The product thinker answered the two questions left open, on 2026-12-27 (dcn-2612271250550300):

26. Neither a saved forge login nor an empty chair stops a start, for a fenced session's workers and the landing reviewers among them.
27. Sending is allowed as well: what those workers commit goes out under that login, by abcd's own hand from beyond the fence, present or absent. A landing still passes its reviews, the full check and the queue, and no worker is given the means to push.

The technical facilitator, on auto, after review (dcn-2612300100309108):

28. A session started fenced keeps every agent and check it starts fenced, whatever the computer's sandbox switch says, and is not opened where that cannot be done. Decisions 26 and 27 cover only launches that are themselves fenced, and the offer is not turned on before the sandbox is the default.

## Decomposition

Hand-run four-piece table (itd-84), 2026-12-26.

| Part | Type | Home |
| --- | --- | --- |
| the choice to fence a started session, saying first what stays open | capability | this intent |
| workers, pushes and landings only from outside; requests untrusted; abcd runs no branch code unfenced | trust rule | an ADR and a brief invariant, written by a step of the spec |
| starting a worker, and sending its commits, where the person's login is, present or away | trust rule | decisions 26 and 27; the build amends the ADR and the invariant |
| no coordinator is the only one, and claims live on the shared remote | stance | the principle coordination-lives-on-the-shared-remote |
| deriving the limits and carrying requests | plumbing | the spec, on the sandbox's seam |

Verdict: SPLIT, the capability here and planning owing the trust rule an ADR. Confirmed on auto for the technical facilitator, by no person, so not graded into the calibration note. The filing pass's `refines` link to itd-2612161413391767 was a false match and is removed.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: The technical facilitator, on auto, expects that a coordinating session held by the operating system loses little of what its work needs, because what reaches further fits a short list of requests abcd serves from outside. Wrong if the host cannot do a real exchange inside the limits, or if a day of coordinating cannot be done without lifting them.
