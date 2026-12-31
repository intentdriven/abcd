---
id: spc-2612261243535264
slug: a-session-abcd-starts-can-be-held-to-one
intent: itd-2612261012278427
origin: researcher-authored
production_mode: hand-written
---
# a-session-abcd-starts-can-be-held-to-one

## Summary

This spec delivers [itd-2612261012278427](../../intents/planned/itd-2612261012278427-a-session-abcd-starts-can-be-held-to-one.md) and stands on the sandbox's spec, [spc-2610161751056096](spc-2610161751056096-a-person-who-leaves-abcd-to-run-on-its.md). "Sandbox step N" below means a step there.

Until step 12 wires it, the start command behaves as today. Invariant 25, and rule 4 of adr-2610222026262980 behind it, bind until step 12 amends both. Until then a test or a lab starts a worker only on a computer or account that holds no forge login of the person's, with a made-up one where one is needed.

## How It Works

### What is remembered

For each project the person's computer keeps whether to fence, whether every website is open, any sites added and the ceiling on workers: four at once as shipped, which the person may raise. The number agreed at the start counts every worker started. They live in `~/.abcd.noindex/config.json` under the repository's root commit, read from the machine layer only, as sandbox step 6 reads `runner.sandbox.*`.

Only the start command writes them or takes the yes to workers, only for a person: at a terminal, after a finished look up the processes found no host session. `readCaller` (`internal/surface/cli`) reports both, unlike `person()`. The command also changes an answer, by flag or asking again, keeping other keys; a session cannot write abcd's home.

Installed versions read that file too, so the new keys sit under a top-level `session`, which they must leave alone.

### A profile folder for each project

A fenced session runs on a profile folder of its project's own, `~/.abcd.noindex/session-profiles/<root-commit>/`, made by a function in `internal/core/runner`. It sits outside `profiles/`, where a drive looks. The session may write the folder, but not its `settings.json` or the names the runner holds as loaded and run by the host (`wallLoaded`).

### The session's policy

The fence package gains a launch kind for a session: a lane's lists, for worktrees on `build/` branches, with these differences:

- writes include the folder of the session's worktrees, the profile folder as above, and the folder requests are written to;
- in each worktree, the host's settings, hooks, server lists, agents and commands are denied for writes; `CLAUDE.md` and `AGENTS.md` are left open (technical facilitator, on auto, 2026-12-26);
- reads cover no other project, no worktree that is not the session's and nothing of the main copy's working tree;
- hosts are a lane's, plus the project's additions and, where abcd holds a search key, the search service;
- the only terminal is the one abcd makes for it.

Commits are unsigned (sandbox spec, "Commits inside the fence").

The runtime leaves `/tmp/claude`, `~/.npm/_logs` and `~/.claude/debug` writable to every launch. The session gets its own temporary folder (`CLAUDE_CODE_TMPDIR`); where step 1 finds the host works without those three, abcd's rule closes them, and otherwise the start lists them as shared.

Each start derives it from abcd's lists and the machine's settings; neither the repository nor an earlier session widens it.

### The session's worktrees

A fence's lists are fixed when it goes up, so the start opens one folder for all the session's worktrees, `~/.abcd.noindex/worktrees/<root-commit>/session-<16 digits>/`, each named `session-<16 digits>-<n>`. A worker's worktree sits directly under the project's folder, named likewise.

In each of the session's worktrees, a later one included, these stay closed: the `.git` file, the host files listed above and, in its git folder, the names the sandbox spec denies because they can redirect git or make it run something. The session cannot supply one that is missing, swap one or delete one, by git either, nor delete a worktree. Other work and commits go on.

A later worktree comes from outside. abcd first builds it and its git folder beyond the session's reach, then moves both in (the worktree by `git worktree move`, run outside), and points `.git` at that folder last, since git refuses to move a worktree with a `.git` leading elsewhere. The new `.git` is written beyond that reach too, exclusively and with an unguessable name, and moved into place following no link. abcd never writes outside the fence through a path the session can change.

For a branch with a submodule entry, abcd refuses a later worktree before making anything, saying why; earlier ones are unaffected.

Step 5 teaches `scan` (`internal/core/ahoy/worktree`) the session's folder, so `list`, `prune` and the sweep keep these while the session lives and remove the empty folder. This is untried on Linux.

### The terminal

The person's terminal stays outside the fence: the start command runs the fenced host on a pseudo-terminal, relayed to the window in raw mode.

The relay drops every sequence that would set the clipboard or ask what it holds, in each form a terminal reads. At the end it reads off whatever the terminal has yet to answer, restores the keyboard, mouse, paste and screen settings, and only then returns the window to the shell.

In a session no terminal opens by its device path, the session's own included, nor does `/dev/ptmx`, so none is made. By path only device control on abcd's terminal is allowed; the host works through the handles it starts with.

### The runtime's library

A session's fence goes up through the runtime's library: a short script inside abcd's binary, written at each start outside the session's reach and run by the interpreter the runtime's command names, has the library wrap the command, adds abcd's rules and starts the result on abcd's terminal.

Sandbox step 7 puts every fence up this way and admits the library entry and interpreter. The script stops unless the wrapped command has the one shape it knows, every start tries the rules from inside, and an untested version is named to the person.

### Ports on this computer

The session and its full check get the sandbox spec's "Ports on this computer" (dcn-2612261317439293), built in the srt adapter, with the session's own proxy open to it. The callback below refuses `localhost` by way of the proxy; a direct connection follows the port rules.

### Every website

With the setting on, the script passes the library a callback for hosts off the list, on the runtime's own proxy; with it off, the list is strict.

For every such host, however its address is written, the callback admits ports 80 and 443 alone. Refused are `localhost` and names under it, single-label and `.local` names, a bare address, and whatever is or leads to this computer, a private or link-local network or cloud metadata, whose ranges abcd lists as closed. A home device goes on the list by its address.

A session does not use an upstream proxy; a computer reaching the web only through one is told it cannot have every website.

### The search key

abcd searches from outside with a key from its own credential store, which never enters the session, and drops one found in the shell's environment.

### The parent and the requests

The start command stays as a fenced host's parent, its workers under `internal/procgroup`, so they end if it is killed. When the session ends it ends the host's process group, stops the workers, brings commits out, removes the request folder and leaves claims to lapse or be released. abcd gives `.git` back to the main record once commits are out and every session process has ended, else at a later look.

A program that left the group (`setsid`) may run on, fenced; local ports stay open to it, the website proxy ends with the runtime.

A request is a small file under abcd's home: a number, a kind and its fields. The session writes requests and only reads replies. abcd reads each as hostile: a plain number for a name, an ordinary file of bounded size with no second link, opened without following links, parsed strictly, complete only once moved into place. Requests are served one at a time in number order, up to a ceiling, and an answered number gets the stored reply. The command waiting inside gives up at a deadline, calling the outcome unknown.

The kinds are the intent's closed list (Inside and Outside).

No field names a file, a machine or a program. A reservation names a record; abcd takes its footprint from the remote's default branch, as `build` does, and refuses a record with none.

A request to open a pull request carries a title, a text and a session branch by the name abcd gave it; the base is the default branch. abcd adds the lines its own carry (`composeBody`). Title and text must pass what a commit message must (private names, session addresses and tool footers, a quoted person) and `judgeBody`. Where the branch has a pull request open, the reply names it.

### Commits, landing and workers

Each session worktree gets a separate git folder, and sandbox step 4's fenced bundle command and checked intake run while the session still writes, more than once. abcd never runs git in a worktree the session can write (sandbox step 5).

A requested push or landing takes its own path in `internal/core/landing`, leaving `abcd land` alone:

1. The commits are brought out to the branch in the main copy.
2. The commit check of sandbox step 20 reads every commit the push would publish.
3. Where the head differs from its merge base with the default branch under `.github/workflows/`, `.github/actions/` or a folder holding `action.yml` or `action.yaml`, abcd sends nothing: it holds the commit and names it, its branch and the files, for the person to push. The message says why, that no check has run, and to read it first: the push hook asks for a preflight receipt, and a `make preflight` run by hand for one runs the branch's code with no fence.
4. Where the person's git signs, abcd signs as sandbox step 21 does, keeps each unsigned and signed pair under its home and puts later commits on the signed ones. A record naming a commit that signing would replace refuses the request.
5. The full check runs fenced, as sandbox step 17 fences a drive's preflight, in a detached worktree at that head; abcd keeps the pass under its home.
6. abcd pushes that commit from a second worktree of its own, which no fence is ever given, with hooks off (`gitutil.NetContext`), never forced and never to the default branch. It makes the hook's checks itself: a pass recorded for this head, no protected or clashing branch name, and no armed merge left standing on a branch that moves.
7. A landing then arms the merge as `abcd land` does, on auto only over the passes below.

Both worktrees are made with hooks off and content filters blanked (`gitutil.ExecPins`, `gitutil.FilterOverrides`).

Wherever abcd searches for a preflight receipt, a review receipt or an approval, a worktree named `session-<16 digits>-<n>`, the session's or a worker's, counts as empty, and is ruled out before any git runs in it, and recording an approval there is refused. So does `scripts/preflight-receipt.sh`, which the push hook asks, judging the name in any letter case, in the path as given and resolved.

On auto a head merges only after passing a code reviewer and a security reviewer. The build loop already starts such a pair through the runner, where routed, and writes the receipt (`dispatchAwait`, `landing.WriteReviewReceipt`). Step 10 and the review verb (dcn-2612170910000611, iss-235) share that code, readied for a branch with no run by whichever comes first; the loop's reviews stay unchanged. A landing or review request has abcd do items 1, 2 and 4 above, then launch both: each fenced, in a fresh worktree abcd adds at that head, named as a worker's, able to write its return and temporary files only. The request carries just a session branch. Both runs are recorded under abcd's home, and the receipt goes into abcd's own worktree, where the merge gate looks. The reply carries each verdict, and only two passes arm a merge. A review by the session's helpers only advises it. Off auto a merge still waits for the technical facilitator's approval, and abcd starts no reviewer.

If [spc-2612231439181841](spc-2612231439181841-a-review-counts-only-when-abcd-can-trace.md) is built first, step 10 writes its receipt as it says; if not, its build takes these launches in.

A worker is a lane launch through the runner under sandbox steps 10 to 12 and 18, with a lane's policy derived from the record and role named, and no push or forge login. It runs on the project's session profile, never a drive's. Two checks refuse that folder as they stand. `DriveProfile` looks only under `profiles/`, so the function making the folder hands the launch its `runner.Profile`. `login` (`internal/core/fence/policy.go`) takes a profile only there, so step 10 teaches it this folder, with a stage home apart from every drive's. Its commits are checked on return and leave only by the path above. Both reviewers count as workers.

**Fenced throughout (dcn-2612300100309108).** A session started fenced has every agent and check it starts fenced too, each worker, both reviewers and the full check, on the project's answer and whatever `runner.sandbox.off` says, set or unset. Where that cannot be done the session is not opened, and a launch whose fence fails starts nothing.

A saved forge login on the computer stops neither a start nor a send, person there or away (dcn-2612271250550300). Off auto, an absence adds no worker to what was agreed (criterion 6). abcd judges away by its away record, and one it cannot read counts as away. A build or drain typed inside is refused, naming the request to make.

## Linux

A session has no Linux fence until one is planned and built, after sandbox steps 27 to 33. Until then a start there offers nothing. Where the project's answer is fenced it is refused, saying why and how to change the answer. Any other starts as today and claims no fence.

## Not Known

- Whether the host signs in from a file in its profile (if not, the sandbox spec's question (f) returns to the product thinker).
- Whether the host's shell tool needs a terminal of its own, which the rule refuses.
- Whether the host works with the runtime's three shared folders closed.
- Whether the host ends when the parent is killed and its terminal hangs up.
- Whether git works in a worktree and git folder made after the fence went up; step 3 finds out.
- Whether a program inside can use the clipboard directly (step 1).

## Acceptance Criteria Coverage

| Criterion | Step |
| --- | --- |
| 1, 2 | 2, 5 |
| 3, 8, 11, 14 | 5 |
| 9 | 1, 5 |
| 4 | 3, 7 |
| 5, 6, 16 | 10 |
| 7 | 1, 3, 4 |
| 10 | 7 |
| 12, 13 | 3 |
| 15 | 6 |
| 17 | 8, 9 |
| 18 | 6, 10 |

Step 12 sees all eighteen.

## Footprint

- packages: internal/core/fence, internal/core/fence/srt, internal/core/layered, internal/core/sessionchoice, internal/core/sessionlink, internal/core/sessionserve, internal/adapter/brave, internal/core/runner, internal/core/implement/loop, internal/core/landing, internal/core/ahoy/worktree, internal/core/sweep, internal/surface/cli, internal/core/surface, scripts, commands, docs, .abcd/development, AGENTS.md
- tests: unit tests; `fence`-tagged tests on a Mac; labs with the real host at steps 1 and 12

## Steps

_A `needs:` line can name only a step of this spec (iss-2611011331010643), and nothing enforces "waits on": before such a step, find the landed line of each sandbox step named, and leave it while one is missing._

1. Work at the real host inside the limits, signed in
   - needs: none
   - shares: one signed-in sitting with sandbox step 10 (on screen here, print mode there), whose record also serves sandbox step 18
   - packages: .abcd/development/research/notes
   - tests: a lab on a Mac. Seen first: the host is unusable when only the runtime's own command starts it. Then, with a go-between terminal, abcd's settings and rule and, in a throwaway profile, a login file placed by the person: an exchange, a shell command, a helper, a resize and an interrupt. Whoever conducts the lab keeps its contents unseen, as sandbox step 10 says, and notes about it just where the host looked, its owner, its mode and if signing in succeeded. Also record any terminal the shell tool asked for, every refused path (each path and owner written as that step says, naming no account) and whether the shared folders can be closed. See installed releases ignore `session`. Try the system's clipboard tools from inside on a made-up string. Criteria 7, 9
2. Keep a project's answer and settings on the person's computer
   - needs: none
   - waits on: sandbox step 6
   - packages: internal/core/layered, internal/core/sessionchoice, internal/surface/cli
   - tests: a write with no terminal, under a host session or after an unfinished look changes nothing, each seen failing first; a repository's value is ignored; other keys survive a write; with nothing set the ceiling is four. Criteria 1, 2
3. Give a session its policy and its fence
   - needs: 1
   - waits on: sandbox step 7, its port rules included, and sandbox step 4, whose separate git folder the worktree tests use
   - packages: internal/core/fence, internal/core/fence/srt
   - tests: `fence`-tagged on a Mac: under abcd's rules another terminal refuses a write and a read, no terminal opens by its device path, its own included, `/dev/ptmx` refuses to open, `/dev/tty` opens, and input pushed into its own terminal is refused. Writes to the main copy, a worker's worktree and each steering file are refused, and to the shared folders where step 1 allows. A worktree put into the session's folder from outside once the fence is up takes writes and a commit, and refuses its `.git` file and closed files in any letter case. No act from inside supplies, swaps or deletes a closed name or a worktree, in it or its git folder, while other work goes on (criterion 13). With every website on, this computer, a private network and a host that leads to either are refused however the address is written, as are a port other than 80 or 443, cloud metadata, a single-label name and a `.local` name, and a public host answers; where the web is reached only through an upstream proxy, every website is refused and the start says so. Looking into a process outside the fence is refused; the session still sees into a child it started. An unfamiliar wrapped command starts nothing. A server listening before the start can be neither reached, on loopback or the computer's own address, nor its port listened on; a test's own answers. Criteria 4, 7, 12, 13
4. Run the host on a terminal of abcd's own
   - needs: none
   - packages: internal/surface/cli
   - tests: on a private terminal with a stand-in child, seen failing first: its terminal is not the person's; keys, interrupt, resize, termination and hangup reach it; its exit status returns; the person's terminal is left unchanged; its process group is ended. A clipboard write or query, bare, wrapped for `tmux` or `screen`, or split across two reads, never reaches the window; a reply the terminal sends after the child ended never reaches the shell; modes the child left on are off. A program that left the group survives but, the terminal closed, reads an end and can neither write nor reopen it; record what `/dev/tty` gives it, and what a killed parent leaves. New files only. Criterion 7
5. Open a fenced session
   - needs: 2, 3, 4
   - waits on: sandbox steps 4, 7, 11 (its look for hard links into the worktree, run before the session opens), 13 (the runtime's placeholders are swept), 15 (the guard and hooks work inside) and 18 (the look at the login file), as dcn-2612300100300879 records
   - owed: the list of limits in itd-2612261012278427, under "Where the Limits Stop", takes the limit of the condition below when the intent is next opened; the intent is planned, so that change waits for the product thinker
   - builds: a condition of this step (dcn-2612311146337555): a person who chooses a fenced session is told its limits there, among them that an agent inside the fence can start a background service already installed on their account and that what the service does is not held by the fence
   - packages: internal/surface/cli, internal/core/runner, internal/core/ahoy/worktree, internal/core/sweep
   - tests: the worktree is named and placed as above, and `list`, `prune` and the sweep keep it as the store's while the session lives; each project gets its own profile folder, an unfenced start none; a planted forge token variable reaches the session today, seen first, and is absent; a login in the git settings refuses without printing it; the printed lists equal the policy's, that folder among them; no login file refuses with the step; a runtime that cannot start opens nothing where fenced, and on Linux a fenced answer opens nothing; the proving launch runs under these lists, judged from outside; switched off, output is unchanged; a login file that is a link, has a second name or is open to group or other refuses the start, naming the step that mends it, judged as sandbox step 18 judges it; inside, the guard's hook completes and a command it refuses is refused with its reason; once the session ends, no placeholder of the runtime's stays at a closed name; a fenced project still opens fenced with `runner.sandbox.off` true, and where no fence can go up it opens nothing; the choice of a fenced session tells the person, with its other limits, that an agent inside it can start a background service already installed on their account and that what the service does is not held by the fence, seen first saying nothing of it. Criteria 1, 2, 3, 8, 9, 11, 14. Lands alone
6. Carry numbered requests from inside to outside
   - needs: none
   - packages: internal/core/sessionlink
   - tests: a linked, oversized, half-written or oddly named file is refused and nothing is read through it; each kind of "The parent and the requests" is accepted with its own fields; an extra field and an unlisted kind are refused; a repeated number returns the first reply; the ceiling and the deadline hold. Criteria 15, 18
7. Serve reading, claims and search
   - needs: 5, 6
   - waits on: sandbox step 16, whose gate folder the parent serves for runs inside
   - packages: internal/core/sessionserve, internal/adapter/brave, internal/surface/cli
   - tests: status, peers and a pull request's checks come back with no token in them; a claim made on request is read from a second clone, is renewed while the parent lives and lapses after it; a footprint comes from the default branch's record; the key is in no reply and no environment inside. Criteria 4, 10
8. Make worktrees and bring commits out of a running session
   - needs: 5, 7
   - waits on: sandbox steps 4 and 12 (12 finds processes that have broken away)
   - packages: internal/core/sessionserve, internal/core/ahoy/worktree
   - tests: while a stand-in keeps committing, its commits reach the main copy's branch, twice, and a half-written state refuses and later succeeds; another ref or a new submodule entry is refused; a requested worktree appears in the session's folder under a name abcd chose and is written from inside; afterwards git's list, the sweep and `ahoy worktree` (`list`, `prune`) find it there, none taking it for missing; the session can plant nothing at either name, and where something already stands there, a link included, nothing moves, nor is one at `.git` followed; a submodule entry refuses the request; after a normal end or killed parent, `prune` reclaims only once `.git` is back, keeping uncommitted work. Serves 17
9. Check behind the fence, then push, open and land
   - needs: 8
   - waits on: sandbox steps 17, 20 and 21
   - packages: internal/core/landing, internal/core/sessionserve, internal/surface/cli, scripts
   - builds: the path and pull request under "How It Works"
   - files: a new file in `internal/core/landing` for the path; `primitives.go` and `facilitator.go` there for the session worktrees; `scripts/preflight-receipt.sh` for the same; `land.go` and `prbody.go` for what it shares; `.githooks/pre-push` is read for what it asks and not changed
   - does not use: `Land`, `resolveBranch`, `gate`, `makePreflight`, `push`, `Receipt`, `receiptOutsideLanes`, `ownReceipt`. It may share `checkOrigin`, `Landed`, `mergeConflicts`, `withdrawBeforePush`, `stopHold`, `releaseHold`, `announceStep`, `enqueue`, `composeBody` and `judgeBody`
   - tests: a receipt forged in the session's or a worker's worktree counts today, for abcd and for a push by hand, seen first, then for neither, nor does an approval; with no pass of abcd's the fenced check runs first; a hook, a script the push hook calls or a build file changed on the branch leaves no mark outside the fence; a changed workflow or action file is kept back, named and called unchecked, in a message that says to read it first and that a preflight by hand runs the branch's code with no fence; on auto a landing arms nothing while abcd has run no reviewer of its own; a commit adding a name on the private list is refused; a failed check pushes nothing; a title or text that fails a check opens nothing; with `runner.sandbox.off` unset and with it true, the full check of a session's branch runs fenced. Criterion 17. Lands alone
10. Start workers on request
    - needs: 8, 9
    - waits on: sandbox steps 10, 11, 12 and 18
    - packages: internal/core/sessionserve, internal/core/fence, internal/core/runner, internal/core/implement/loop, internal/core/landing, internal/surface/cli
    - builds: the worker of "Commits, landing and workers", the wait for its commits, and, for an auto landing or a review request, the reviewer pair by the loop's launch and receipt code (readied here unless iss-235 came first), both of them the host's and fenced, for a role routed to Codex or to a connected model too; no review by Codex or by a connected model is started beside the pair, and where a role was routed to either, the receipt says so (dcn-2612311110271477)
    - tests: off auto, an unfinished look takes no yes and one past the agreed number is refused; on auto the ceiling stops a start, person there or away; off auto and away, a start no earlier yes covers is refused, and an away record that cannot be read counts as away; with a made-up saved forge login, a worker and a reviewer start, its commit is pushed and landed, away included, and it can neither push nor read that login; a worker's policy is no wider than a lane's, with no push; a made-up model login signs it in from the session profile, with no drive's profile on the computer and with several; its worktree is outside the session's folder, named in that form; a returned commit adding a private name is refused; killing the parent leaves no worker; a build typed inside is refused. On auto, a passing pair the session's helpers wrote arms nothing, seen first arming a merge; a landing or a review request starts both reviewers at the signed head; a test holds a requested pair, not a lane's, to the loop's launch and receipt writer; neither reviewer can write what it reads; with a review role routed to Codex, and with one routed to a connected model, a landing and a review request each start the host's two fenced reviewers and no other, nothing goes to a provider, and the receipt says which role was routed elsewhere; two passes arm the merge and a failing one does not; each takes a place under the ceiling; with `runner.sandbox.off` unset and with it true, a worker and each reviewer start wrapped, and one whose fence cannot go up does not start. Criteria 5, 6, 16, 18. Lands alone
11. Write the trust rule down
    - needs: none
    - packages: .abcd/development/decisions/adrs, .abcd/development/brief
    - tests: none can fail first for a record; record-lint and docs-lint pass. A new ADR and a brief invariant, both worded as what must hold: for a fenced session, starting workers and a merge's reviewers, each launched fenced, pushing and landing belong to the abcd outside, the session's requests are untrusted, and abcd itself runs no branch code on this computer outside a fence. A preflight the person runs by hand on a held commit is outside that rule, and step 9's message tells them to read the commit first. Neither exempts anything wider than dcn-2612271250550300, and adr-2610222026262980 and invariant 25 keep their words until step 12
12. Turn the offer on and prove every criterion live
    - needs: 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11
    - waits on: sandbox step 25, so that the fence is the default before the offer is on (dcn-2612300100309108), and on the settlement of iss-2612300122521255
    - packages: internal/surface/cli, internal/core/surface, commands, docs, .abcd/development, AGENTS.md
    - tests: a lab on a Mac with the real host, under step 1's limits on the login file and on what is written. With the switch off a start offers nothing, seen first; with it on each of the eighteen criteria is seen. The command pages and docs, the name of the command used inside, and the amendments to adr-2610222222326104 and `AGENTS.md` land with the switch. So does the change to adr-2610222026262980 (rule 4) and to invariant 25, which exempts only the workers and reviewers that a fenced session has and that are themselves launched fenced. Lands alone
