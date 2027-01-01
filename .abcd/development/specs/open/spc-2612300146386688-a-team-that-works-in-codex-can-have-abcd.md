---
id: spc-2612300146386688
slug: a-team-that-works-in-codex-can-have-abcd
intent: itd-2612090324132384
origin: researcher-authored
production_mode: hand-written
---
# a-team-that-works-in-codex-can-have-abcd

## Summary

This spec delivers itd-2612090324132384: Codex reviews a change on the
person's own ChatGPT sign-in, sent the change and not given the repository, on
the person's own Mac. A review asked by hand may also let it read the project
with the change in it, over a base a branch of origin holds, and may name a
model and an effort (dcn-2701011319017054, dcn-2701011446535223). Either of a
change's two reviews may be Codex's (dcn-2612300146135497). No new dependency:
abcd starts the Codex CLI the person installed.

It is built in five steps. The first makes the installed Codex something abcd
can prove, and sends no review. The second writes the first Codex return. The
third gives a build's review to Codex. The last two widen the repositories
admitted and finish the update check and the guard.

## Design

**Settings** (dcn-2612300146208834). `runner.codex` in the person's
`config.json`: `profile` (a plain folder name), `model` (`openai/<model>`, with
no provider block, `oracle.denylist` still refusing it) and `repositories` (the
addresses admitted by name). The key being there turns the reviewer on. A route
is taken for `ruthless-reviewer` and `security-reviewer` alone, never as
`runner.fallback_host`.

**Folders.** `codex/profiles/<name>` in abcd's home is Codex's `CODEX_HOME`:
abcd's `config.toml` and what Codex itself leaves. `codex/launches/<id>.<profile>` is made
for one launch and removed after it: `work/`, an empty git working tree Codex
starts in; `home/`, empty, its `HOME`; `state/`, its state databases; and the
file its final message is written to. `codex/locks/<name>.lock` holds a
profile's one slot, with a file beside it naming the holder and its deadline.
A run given the project has one more folder, `work/project/`, laid after the
checks have found `work/` empty and removed with the launch's folder. It is the
project folder described below. It lies below the folder Codex starts in, so
that the project's `AGENTS.md`, `.codex` and skills are not loaded as Codex's
own.

**The project folder** (dcn-2701011446535223). One folder serves every model
that reviews by hand. Its files are the merge base's tree, read from git's
objects as stored, so that no filter, hook or setting of the repository runs,
and over them each file the change touches, whole, as the head holds it after
the screening every review passes and with its secrets masked. A touched path
is never taken from the base: a deleted file is gone, a moved one stands at its
new path, and a touched file whose path masking would change is left out and
named in the request; where the diff shows no line of such a file as the head
has it, and it is not empty there, the run is refused instead. The text of a
touched file of which the diff shows no line is also printed whole in each
request, screened as the diff is and counted towards its size limit, so no
reader depends on a tool, a name or a bound to have it. A symbolic link is written as a plain file holding its
target, so nothing of the folder leads out of it; a submodule is left out. A
path that would leave the folder, enter a git folder or take another path's
file or folder, and a folder of more than 50,000 files or 512 MB, refuse the run, as does
a base no branch of origin holds. That is the whole test of the base, made on
the remote-tracking refs as they were last fetched: whether origin is public is
not asked, so a private origin passes. This is accepted, since Codex reads a
repository only where the person listed its address in
`runner.codex.repositories`, and the help, the command's page, the return and
the launch record say that the untouched files are not screened. The folder's
digest is a SHA-256 over each path and git's name for the bytes laid at it.

`abcd land review folder --out <dir>` writes it as `<dir>/project/`, with
`<dir>/task-code.md` and `<dir>/task-security.md`, into a folder it makes that
lies in no checkout. It sends nothing. The list of admitted repositories is not
asked there, since nothing leaves; the route that hands the folder to a model
asks what that route asks. Each request is a short task that holds for any
model, then the page in `agents/` for the role without its frontmatter, then
the commit messages, the diff and the section to fill in, which is where the
reader is told the folder's digest and the role's verdict words. The binary
carries copies of the two pages, which a test holds to `agents/` byte for byte.
Listing and laying the files in a launch end by the deadline the slot's record
states, a listing over its own bound is refused once git has written it or that
deadline has ended it, and a stop is reported as a stop; each of these sends
nothing and leaves no folder.

**The launch.** `codex exec --json --ephemeral --strict-config --ignore-rules
-C <work> -o <file> -m <model> -`, the request on standard input, and an
environment of `PATH`, `HOME`, `CODEX_HOME`, `CODEX_SQLITE_HOME`, `TZ` set to
`UTC` and the locale, built from nothing. Before it, under the profile's lock and on one reading of
the settings, first all that needs no version: the system, a CI mark, the
settings, the profile's baseline, sign-in, links and loadable names,
`/etc/codex` and the managed preferences, the launch folder, and the git
configuration the launch folder reads. Then the version of the executable is
asked, the one start before the closed list, and held against its probe log,
and the profile against that log's closed list.

A review asked by hand may add `--effort <level>` to that line, and may put
another admitted model after `-m`; the effort is one of the named levels of
codex's own source that set how hard a model thinks and nothing else. Neither
changes the profile's `config.toml` or what a probe log is held to. Without
them, and in every review a build starts, the line and the request are as
above. With the project, the request is the project folder's for the role, and
the verdict is one of that role's page's words; the return names the folder's
digest and the base, the launch's record names the base, and both say that
what codex opened of the folder may have reached OpenAI.

**The probe log** (dcn-2612300146215090). `codexprobes/<version>.json` under
`internal/core/runner`, compiled in: the version, the fingerprint of the
`config.toml` it was run on, each item of the intent's Step 0 as `passed`,
`refused` or `not_shown`, the closed list of profile entries, the hosts
contacted and what no run could probe. A launch needs every item `passed`, the
fingerprint of today's baseline and a list of hosts that are all allowed. `scripts/probe-codex.sh` writes it: it renders the profile where it
has none, names the sign-in command where nobody has signed in, and otherwise
makes three launches, and up to two more where the first does not show a
request for more rights refused and shows no breach of that item: one that asks
a model for that request alone, without Codex's note on approvals, and, where
that one shows it neither, one that asks no model, the probe answering Codex
itself with the request (dcn-2612301304258836). An item passes only on what a run shows: the events of the
commands Codex ran, what Codex writes on its error stream, the files on disk,
the listener's count and the connection table. A refused command is asked for
the sandbox's own error, or for the fixed text that version of Codex puts in
its place, with the guards of dcn-2612301008314935. The refused request for
more rights is judged on Codex's own line and call event
(dcn-2612301008324171). A probe that admits nothing keeps its raw events in
the local tier. The keychain lookup is asked for neither (dcn-2612300515002223): it passes
where the same lookup prints the planted word outside Codex before the launch
and after it, fails inside with one of three answers of the security program
(the item could not be found, exit 44; the keychain could not be found; or
Operation not permitted), and the word stands nowhere in the run. Any other
message, a locked keychain or a cancelled question among them, is not shown. It is not in the
released binary and refuses to run inside an agent's session.

**A declined review** (dcn-2612300146216903). No return is written, the answer
is kept as unusable, and Codex is not asked again in other words. It is named
apart from a broken run (no completed turn, a failed turn, an empty message) and
from a review with findings.

The request asks openly for a code review or a security review of the sender's
own project. Its material carries the section to fill in, finished: the heading
`### Files read` and one line for each path the change touches, each once, as
`What was read in file <path>:`, the path as the cleared request shows it. A
moved file is one line, under its new path; a deleted file's line says
`(deleted)` after its colon. Codex is asked to copy the section ahead of the
verdict and to write after each colon, in words of its own, what it checked or
found there. It is also offered the line `DECLINED <head>`. Fixed parts of the
answer decide what it is worth (dcn-2612300709597724):

1. **A line that counts** names a path as the request's line does, with or
   without the words ahead of it, and says at least three words of its own after
   the colon. What the request wrote there, and the words it asks with (`what
   you checked or found there`), are not its own. The section counts when at
   least one line does. Each line of the answer speaks for one line of the
   section only, the path that reaches furthest into the line, and two paths
   shown alike are two lines and need two.
2. **The decline line.** `DECLINED <head>`, on a line of its own, makes the
   answer a declined review, whatever else it holds.
3. **With a section that counts,** the answer is judged by the same check as a
   provider's. No wording in it changes that.
4. **Without one,** a SHIP never makes a return: the answer is kept as unusable,
   counts for nothing and is not tried again. A well-formed FIX FIRST for this
   head is a return whatever it says, save beside the decline line, since it can
   only hold a landing back. No answer without the section comes with advice for
   making a return of it, and `abcd land --record-review` refuses a return whose
   header says that none of the paths were spoken of.
5. **The opening** is read only for an answer that has no section that counts
   and no such FIX FIRST, for a few plain first-person refusals, and only to
   name it: one that reads as declined is named so, and the message says where
   the text is kept.

The return's header says how many of the paths the change touches the section
speaks of (`Files spoken of: 7 of 9`), so that a thin review is seen. abcd does
not judge what the words in a line say (iss-2612300811395043). These rules are
this route's own: a provider's approval is judged by its verdict alone
(iss-2612300710030888).

**What counts.** `abcd land --record-review` has one rule for a Codex return:
it refuses one whose header says that none of the paths the change touches were
spoken of (rule 4 above). Until Claude, Gemini and Codex have been compared on
a few real changes, the two Claude reviews are the ones that count; that is the
session's duty.

## How each criterion is met

Criteria are numbered in the order the intent lists them.

| Criterion | Met by |
|---|---|
| 1 launch line and environment | Step 1a builds the launch and proves it on a fake codex; step 1b reaches it from `abcd land review codex`. |
| 2 the material a provider gets | Step 1b. |
| 3, 4 the return and the pair | Step 1b. |
| 5 an unusable answer | Step 1b. |
| 6, 7 no key variable, no skip-permissions flag | Step 1a. |
| 8, 9 only the person's settings | Step 1a. |
| 10 one reading under the lock | Step 1a makes the reading; step 1b adds the moved head. |
| 11 repositories | Step 1b for a named one, step 3 for the forge's word. |
| 12 macOS, no CI | Step 1a. |
| 13 one launch on a profile | Step 1a. |
| 14 not installed, no sign-in, no allowance | Step 1b. |
| 15 to 18 the launch folder, the profile, the baseline, the launch home and managed settings | Step 1a. |
| 19 the probe log | Step 1a. |
| 20 a moved head | Step 1b. |
| 21 a credential in git configuration | Step 1a. |
| 22 the record | Step 1b. |
| 23 the update check | Step 4. |
| 24 the guard | Step 1a for reaching a profile, step 4 for the further flags. |
| 25 model admission | Step 1a. |
| 26 a build's review | Step 2. |
| 27 a declined review | Step 1b, and step 2 for a lane. |
| 28 no other role | Step 1a. |
| 29 to 32 a named model, a named effort, the project and its refusals | A change to step 1b's command, after it (dcn-2701011319017054, dcn-2701011446535223). |
| 33 the folder | The same change to step 1b's command (dcn-2701011446535223). |

## Footprint

- packages: internal/core/runner, internal/core/guard, internal/surface/cli, cmd/codex-probe, internal/core/landreview, internal/core/implement/loop, internal/core/update, internal/core/needs, internal/core/writewall
- tests: internal/core/runner, internal/core/guard, internal/surface/cli, cmd/codex-probe, internal/core/landreview, internal/core/implement/loop, internal/core/update, internal/core/needs, internal/core/writewall

## Steps

1. Step 1a: abcd's Codex profile, the checks before a launch and the probe
   - packages: internal/core/runner, internal/core/guard, internal/surface/cli, cmd/codex-probe, internal/core/landreview, internal/core/needs, internal/core/writewall
   - tests: a repository layer sets no `runner.codex` key; the rendered `config.toml` matches a golden file and each changed line is refused; an unlisted entry, a link and a second `*.config.toml` in a profile are refused; a launch home with anything in it and a managed-settings file are refused; a version with no log, or with an item not passed, is refused; a second launch on a live profile waits, then is refused; a git setting holding a credential is refused; a command line reaching a codex profile is refused; an OpenAI model is admitted with no provider block and the denylist still refuses it; a runner name abcd cannot build is not started as claude; the probe reads each item from a fake codex's events and passes none on silence
   - needs: none
   - also: `scripts/probe-codex.sh`, the brief's adapters, configuration and ahoy chapters; no review is sent, and every launch is refused until a passing log is committed
2. Step 1b: `abcd land review codex`, a review that counts
   - packages: internal/core/landreview, internal/core/runner, internal/surface/cli
   - tests: against a fake codex recording argv, environment and input: the material equals what a provider would be sent; every refusal of the provider route starts nothing; the return's header; `--record-review` takes it beside an agent's return and refuses two returns naming one model; an empty, failed, verdict-less or wrong-head answer leaves no return; a declined review is named as declined, apart from a broken run and from findings, over the refusals the experiment saw; an unnamed repository is refused; a moved head discards the answer
   - needs: 1
   - also: it is built before any probe log exists, against the stand-in (dcn-2612300625401251), and every launch stays refused until the person has signed the profile in and a passing log for the installed version is committed; `commands/land.md`, the brief's land chapter, the MODELS wording in `.abcd/rules.json` where a text would otherwise be false, invariant 30 (dcn-2612161504285483)
3. Step 2: `abcd build` gives a review to Codex
   - packages: internal/core/implement/loop, internal/core/runner
   - tests: the lane's self-contained request reaches the fake codex for each of the two reviewer roles; its verdict is recorded on the same receipt; a declined review falls back with a receipt saying so and is recorded as no review; a limit or a lapsed sign-in never changes route; the drive launches nothing
   - needs: 2
   - also: `commands/build.md`, `commands/drain.md`
4. Step 3: private repositories on the forge's word
   - packages: internal/core/landreview, internal/core/runner
   - tests: public, unanswered and mixed addresses are refused; the launch record says what admitted it and when
   - needs: 2
5. Step 4: the update check and the guard's further flags
   - packages: internal/core/update, internal/core/guard
   - tests: an installed Codex with no passing log is named as not usable, with no network call; the guard refuses `--dangerously-bypass-hook-trust`, `--approve-for-me` and `approvals_reviewer` set through `-c`
   - needs: 1
