# Changelog

All notable changes to abcd are recorded here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and abcd
uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html) with a
leading `v`.

Before v1.0.0, a minor release may make breaking changes: a record
declaring `impact: breaking` bumps the minor, and its entry is an **Added**
line that states the break. A derived section carries only **Added** and
**Fixed**: the composer that writes it sees the records that shipped and
not the previous release's surface, so it does not claim what changed,
was deprecated or was removed (iss-2609011207114761). The version number
is the signal; sections at v0.6.0 and earlier were rolled by hand and
some carry a **Breaking** heading.

## [Unreleased]

## [0.19.4] - 2026-12-31

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

Targeted and not shipped in this release, so each targets the next release (`next`): itd-2612041215520761 (targeted `next`), itd-2612041215537886 (targeted `next`).

### Added

- **A build can give one of its two reviews to a Gemini model on Vertex AI.** To switch it on, connect the provider at a terminal with `abcd ahoy connect <provider> --api vertex`; then, in your own `~/.abcd.noindex/config.json`, list it in `oracle.bundled_context_providers` and set `oracle.connected_review`: `role` (`code` or `security`), `provider`, `model`, and `place` (`first` or `second`) where the role runs two reviewers. A plain `abcd implement step` then sends the review and files the verdict. The provider needs a key, a weekly spending figure, and a model it lists that abcd has a price for. For a provider of another kind the host still reviews. The model takes one reviewer's place and is sent the change, not the repository. Where each role runs one reviewer, a build refuses to start with this model on one role and Codex on the other. `abcd drain --drive` sends no connected review, and an automatic planning run starts as it would without the setting. The weekly figure limits a build's connected review and no other call: a review you start with `abcd land review` is held to no figure. (iss-2612311104014984)
- **Codex can review a branch, and give a build's code review, security review or both.** It runs the Codex CLI you installed, on your own ChatGPT sign-in: `abcd land review codex [--role code|security]`. To switch it on, set `runner.codex` (`profile`, `model` as `openai/<model>`, `repositories`) in your own `~/.abcd.noindex/config.json`; for a build, also set `roles.ruthless-reviewer.runner` or `roles.security-reviewer.runner` to `codex` and list `codex` in `oracle.bundled_context_providers`. Codex needs its own profile and sign-in: in a source checkout of abcd, run `scripts/probe-codex.sh` (with `--profile <name>` if yours is not `reviewer`), which makes the profile, then sign in with `CODEX_HOME=~/.abcd.noindex/codex/profiles/<profile> codex login`. A refusal that asks you to run the script adds your profile's name where it is not `reviewer`. It runs only on macOS, never in a CI run. Only a Codex version with a passing probe log built into your abcd is started; this release has one for 0.180.0. For another version, run the script again once signed in: it writes a log, which has to be reviewed, committed and built into the abcd you run. Every address git would fetch from or push to must be in `runner.codex.repositories`, so a repository with no remote cannot be reviewed. Codex is sent the change, not the repository. In a build it takes one reviewer's place in each role you give it, and where each role runs one reviewer, a build refuses to start with Codex on one role and a connected model on the other. `abcd drain --drive`, a model trial and an automatic planning run ask Codex nothing. No provider may be named `codex`. (iss-2612311104020806, iss-2612311109385221)
- **With the facilitator on auto, the shell guard refuses commands that can loosen a GitHub setting.** While `facilitator.mode` is `auto`, certain forms of `gh api`, `gh repo edit` and `abcd ahoy remote apply --yes` are blocked under `github-settings-person`, among them changes to rulesets, branch protection, visibility, the default branch, secret scanning and push protection. Where the mode cannot be read, it warns instead. It judges only a set list of settings, also refuses some changes that only tighten, and catches mistakes rather than a determined agent. (iss-2612251722010994)
- **`abcd guard probe` shows what a shell does with a line, inside a sandbox.** Every line is judged before any runs, and a line that holds a delete's name, or that the guard blocks or cannot read, refuses the whole run. Each line then runs under a macOS sandbox that can write only one new folder and the null device, and has no network. Where the sandbox cannot be proven first, Linux included, nothing runs. (iss-2612170710530084)
- **While a release is reserved, another full test run on the same computer can wait for its runs.** A full run started with `abcd implement load --wait` by anyone but the reservation's holder waits while a release run of the holder's is queued or running at the gates there, for two hours at most. With no such run it starts and says none was found. Both lines name the release and when the reservation ends, and the holder unless the reservation cannot be read. Every full run of the holder's counts as a release run. Narrow runs and runs already under way are not held, and a checkout that has not fetched the reservation does not see it. (iss-2612170911526854)
- **A session's title opens with the repository's name**, as `myproject: <name> (v0.19.4)`: the main checkout folder's name, cut at 24 characters, in a linked worktree too. A title abcd set without it gains it at the next prompt, a title that already names a repository keeps it, a title you gave is left alone, and the status line shows the name without it. (iss-2612300933133935)
- **A dark logo for a dark page.** abcd's README, and the header `abcd site build` writes, offer `docs/assets/img/logo-dark.png` where the system asks for a dark page. A repository without that file gets its one logo. (iss-2612301830124454)

### Fixed

- **An agent is refused a change in the main checkout.** In a repository abcd manages, the guard refuses every agent and sub-agent there a branch switch, a commit, a rebase other than a fast-forward of the default branch from its upstream, and a write to a tracked file by a shell command or a file tool (the planning interviewer's edit of its own intent record aside). The refusal names `abcd ahoy worktree add <name>`. This also stops an agent whose shell folder has jumped back to the main checkout. The rule is there to catch mistakes; it is no wall. (iss-213, iss-2608230847432285)
- **A session whose end hook never ran is saved at a later start.** In a repository with a commit, each session start leaves a marker. Once every program the session was open under has ended, a later start saves its transcript and says how many were saved and how many could not be. A session that left no marker is still stored by hand with `abcd history capture`. (iss-2608210934566224)
- **A newer session transcript is no longer filed under the store chosen for an older copy.** One saved again while pending transcripts are being filed is left pending, and the next pass files it by its own directory. (iss-2612310135295291)
- **Setup asks before it takes the `/.abcd/` line out of your `.gitignore`.** It asks where abcd's block holds that line and git tracks a record under `.abcd/development/`, `.abcd/work/` or `.abcd/memory/`, or the repository is set to private. It asks only at a terminal, counts the files git would stop ignoring and names the first few, and a no keeps the line. In a public repository, a tracked settings file alone no longer narrows the block. (iss-223)
- **The shell guard's merge and approval rules read `gh`'s flags as `gh` does.** In `gh api`, a short group of flags led by `-i` is read as the flag it ends in. In `gh pr merge`, a flag's value is read as its value, and `-R` inside a group names a repository. An approving `gh pr review` is refused in every mode, whether the approve flag is alone, long or grouped; a review that comments or requests changes is allowed. (iss-2612251815285489, iss-2612251847024835)
- **The release preview says when the cut's sign-off may be asked.** `abcd launch --dry-run` says the sign-off may be asked once every required review's receipt names the content commit with a passing result, and until then that it waits, naming any review owed. The release-day steps now ask for the sign-off after the receipts. This is a report: it cannot stop the question being asked early. (iss-2612281624101979)
- **More of what abcd moves or removes by itself now stands on a dry run.** A build's landing draws one before it closes a spec or resolves an issue, a verdict ingest before it resolves or declines an issue, the build loop before it removes a handed-back lane's worktree, and the automatic sweep before it removes a finished one. Where the list cannot be read whole or has changed, that move or removal is not made. A landing keeps the moves it had already made; a refused verdict ingest puts the issue ledger back. (iss-2611281623098395)
- **The refusal for a missing release tag says when pushing the tag starts a release:** only where the tagged commit carries a release workflow that a pushed tag starts and that does not refuse it. (iss-2612280327430551)
- **Before you re-run a pull request the merge queue keeps removing, abcd says to read the failed run's log.** After the build loop has armed it again three times at one head and the queue removes it once more, the step refuses and stops for you, handing nothing back. Where the forge names a failed run, that refusal says to read its log first: a check that judges the tree ends the same at the same head, and then the change needs repair, not another run. (iss-2612281905440621)
- The build loop's note on a stuck merge-queue entry says it stops for a person, rather than that it hands the lane back. (iss-2612280327277384)
- abcd's README and website header show its new logo. (iss-2612301616205455)

## [0.19.3] - 2026-12-28

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

Targeted and not shipped in this release, so each targets the next release (`next`): itd-2612041215520761 (targeted `next`), itd-2612041215537886 (targeted `next`).

### Added

- **With the facilitator on auto, a technical question needs a stated reason.** abcd's question check refuses a question headed for the technical facilitator unless an `Only you:` line says why it is still the person's: an act kept for them, their wish to be asked, or a critical matter and its harm. Otherwise the asker is told to decide and record it. In a question to the product thinker, the check now refuses code names too, and more technical terms. (iss-2611241109321287)
- **Choose how long a connected model has to start answering.** `abcd land review <provider> --first-byte-wait <duration>` sets the wait: 10 minutes unless you set it, and at most 30. Reaching that limit names the option, and a request that went out unanswered is noted in the local tier. (iss-2612241043310887)
- **A decision can name the texts it makes out of date.** `abcd decide` takes `--rule-text`, `--no-rule-text` and `--rule-issue` for texts on who may approve or perform an act. In a repository that arms record-lint's `ruling_texts` rule, from the start date set there, a decision recorded without naming changed texts or declaring none is refused, ADRs aside, and a named text left unchanged needs an open issue that lists it. (iss-2612251255369938)
- **A dropped item's commit is kept beside the checklist.** The commit its branch was at is recorded in `checklist.dropped-heads.json`, not in the list. Changing the item's state or references removes nothing from that file; a later drop, or a branch newly named, records a fresh commit, which under other capitals replaces the earlier entry. (iss-2612242056300798, iss-2612242158142409)
- **A checklist write stops rather than work from a partial read.** It changes nothing and says why when a list file could not be checked for secrets or could not be read for a passing reason, or when the file of dropped commits was passed over; run it again. A list file that your account's permissions keep closed is instead set aside under a name the write reports, while the list can still be read from another of its files. (iss-2612261451484667, iss-2612261503101696, iss-2612260354485206)

### Fixed

- **Where git ignores your records, abcd no longer reports filing one that no commit can carry.** In a repository set up as public, a record command run by an agent's session, or by anyone in a linked worktree, writes nothing, names the ignore line and says what to do; working alone in the main checkout, you can still file it yourself. A drain, or a build that opens lanes, does not start and reserves nothing. (iss-2612232149566399)
- **`abcd land review` sends a large or generated file as excerpts around its changes.** A touched file over 200 KB, or marked generated, can go in part, as can further files, biggest first, when the request would otherwise pass 900,000 bytes. Excerpted files are named to the model, in the return and in the receipt, and the secret and private-name checks still read each one whole. A file over 1 MB still refuses the review, with nothing sent. (iss-2612241043273192)
- **An unfinished answer from a connected model does not count as a review.** `abcd land review` refuses an answer the provider does not report as finished, says why it stopped and how long it had grown, and keeps the text in a file that is not a review return. (iss-2612261346265172)
- **A weekly figure set with `abcd ahoy connect` is stored, not yet enforced: no call is held to it.** It is now kept where an older abcd passes over it, so a figure written from now on does not make that version refuse your providers. The default figure v0.19.2 showed for a Vertex AI account is gone. (iss-2612232204479969)
- **`abcd ahoy connect` shows what it removes.** A new choice of uses prints a line for each route it takes away, with the key that puts it back. A weekly limit you answered for one provider is asked again if you go back and change its name or kind; a figure given with the flag stays. (iss-2612230849145419, iss-2612230851352765)
- **The shell guard no longer refuses a project's own build wrapper**, such as `./gradlew test` or `./mvnw test`, merely because it cannot tell which program the wrapper starts. (iss-2612232037339598)
- **The shell guard keeps a branch that an open pull request is built on.** A delete of a branch on `origin` is now refused where an open pull request uses it as its base, as well as where one uses it as its head, and where a list of those pull requests cannot be read in full. (iss-2612230851450421)
- **A branch is called merged by its content only when that is shown.** The worktree prune, the sweep and the guard's delete check replay a change and require the exact result the default branch holds, white space included. A matching patch id alone is not enough, and a branch with a merge commit the default branch lacks is judged as a whole change. With git older than 2.40, they call nothing merged by content. (iss-2612240357493007, iss-2612250414341660, iss-2612250737114005)
- **An older open pull request keeps its worktree.** Open pull requests are now read on their own, so one beyond the newest 500 of any state still counts. Where the forge answers but that read fails or fills its limit, no worktree is called quiet. Where the forge gives no answer at all, as when offline or not signed in, age alone decides. The run's note says which happened. (iss-2612230020203792)
- **`abcd sweep` judges a repository with many old branches sooner**, as do listing and pruning worktrees. An automatic sweep whose time runs out while judging worktrees removes none of them and says it was stopped, and the proof before a worktree is deleted now keeps to its deadline while reading reservations. (iss-2612230106446889, iss-2612250957413346)
- The guard, sweep and ahoy pages now say what a squash-merge test lets go with a deleted branch, which branches a sweep keeps when its time runs out, and what the ten-minute limit on a worktree listing or prune covers. (iss-2612251829006106, iss-2612251829061766, iss-2612251829077535)
- **A finding that turns serious after a release holds the next cut.** A finding raised to major or critical after the last release's tag, or a major or critical one reopened since, is one the next cut answers for. (iss-2612251647043819)
- **`abcd launch ship` no longer promises a tag from a workflow you do not have.** Where there is no `auto-release.yml` of abcd's to tag a merged version, the cut, its practice run and the release-in-flight refusal no longer say that workflow will tag it. (iss-2612232243292255)
- **While you are away, the stop check says less, less often.** With a scheduled look inside the limit it names, it gives a hold for owed work its text once in a chain of held stops. The first text is at most 2,000 bytes and counts other sessions' work without their ids or branch names, repeats are short, and the whole text comes again after a compaction or a new away record. (iss-2612231207304103, iss-2612241928165053, iss-2612242131400579)
- **The away stop check says what else is owed.** Its whole text names other owed items as far as its length allows, apart from those waiting on a running preflight, and hands on one that can move first. A branch of yours contained in a branch whose preflight is running is shown as waiting. (iss-2612201444191976, iss-2612200214065900)
- **The away stop check says what it could not read.** A source of owed work that was not read is named when nothing is found owed, and a checklist that cannot be read is reported with the reason instead of being treated as empty. (iss-2612230851399298, iss-2612230853262038)
- While you are away, a stop that ends up held no longer counts against the wakes allowed without movement, a block that a failed hand-back lets through marks nothing as already said, and the home-folder alarm is given on its own: it holds a session's stop once and then lets it end. (iss-2612230851374779, iss-2612242131384760, iss-2612222340007263)
- **A session is told that the away mode ended, for the right repository.** A session that was given the away notice when it started hears at its next prompt that the mode has ended, and the notice is tracked for each repository separately. (iss-2612231859162549, iss-2612231933142767)
- More of the host's own prompts, among them an observer's report, an activity digest, a sub-agent's hand-back and what an artifact page sends, are recognised as the host's, so while the away mode is on they are not read as yours. (iss-2612231353216703)
- **An earlier abcd can no longer write over your checklist once it has moved.** This version's first write, or a session start, moves the list to `checklist.live.json` and keeps a folder at the old name. An earlier abcd in the same working copy can then still show a copy of the list, but what it tries to add or change fails; update it with `abcd update`. (iss-2612241040232726)
- **Dropping an item no longer makes the checklist unreadable to v0.19.0 and v0.19.1.** A drop's commits are no longer written into the list or its copy. v0.19.2 does not read the file they are now in, so it still counts such a branch as owed. (iss-2612241552008275, iss-2612231303092999)
- **Dropped branches are tracked more faithfully.** An item in work or waiting keeps its branch owed however the name is capitalised, a second capitalisation added beside the first leaves the drop's commit with the first, and a branch's commit is read only at a drop or when the branch is newly named, so another edit does not retire work nobody dropped. (iss-2612261150374560, iss-2612242056289141, iss-2612242127518998)
- `abcd checklist show` and `set` say when the list could not be read, instead of only reporting an unknown id. (iss-2612261150102413)
- **Work an agent hands back is saved first.** The lane's commits go into a git bundle in the run's folder before the lane is removed. The hand-back is refused, with nothing removed, if the bundle cannot be written or the worktree holds uncommitted work; files git ignores are not counted and go with the worktree. (iss-2612230824596066)
- **Saving a lane's uncommitted work takes more care.** It refuses when the copy would leave out a changed tracked file, as with one outside a sparse checkout, and looks again before clearing the worktree, keeping everything if the work has changed by then. A file staged by hand although git ignores it is saved, and only new files held in the saved patch are removed. (iss-2612231540314723, iss-2612231540338673, iss-2612232330319295)
- **`abcd drain --drive` waits for disk space.** While free space is under the load gate's floor, it waits before a lane's preflight and before it starts a lane's agent, and counts nothing against the lane. A preflight that fails while the disk is short is waited on too, up to a limit. (iss-2612231831480238)
- In a run with several issues, handing back one alone after they are recorded as resolved is refused with the two ways that work; and under a stop, a drain's message now says clearly why the drain left a run unhalted. (iss-2612230902078904, iss-2612260035457608)
- **A stuck merge-queue entry is reported as stuck.** The state report says what to do about an unmergeable entry. For one your account queued at the pushed head, the build loop takes it out and queues it again if a step still finds it stuck 30 minutes after one first saw it, and the merge gate still allows it. After three counted tries at one head the step is refused and says what to do; no hand-back is recorded. (iss-2612250957397912)
- **A session's title names the abcd that is running.** It reads the release from the running program, shows a source or dogfood build as `dev` with its commit, and at a later prompt updates a title abcd gave when the version has changed. (iss-2612230851160720, iss-2612230851171675, iss-2612250929519312)
- `abcd status`, `abcd peers` and `abcd implement heartbeat` answer sooner where there are many worktrees, and the status block at the prompt no longer reads unavailable for that reason while another of your copies holds a release. (iss-2612231432434120)
- **`abcd ahoy remote` reads ruleset patterns the way GitHub does**, never counts a pattern it cannot read as protection, and reports a path as not covered, instead of crashing, when a CODEOWNERS pattern is not valid UTF-8. (iss-2612241133110235, iss-2612241401003611)
- `abcd ahoy` reads a commit-msg hook more accurately: a check run through a simple unquoted `${NAME:-abcd}` expansion now counts, and naming the check in an ordinary trailing comment no longer does. (iss-2612230546232364, iss-2612230546258303)
- **abcd has more room as a repository's records and history grow.** Record lookup and the reservation check read up to 200,000 records instead of 20,000, the built-site check reads much larger pages, and `abcd site build` no longer caps the size of the git log it reads. (iss-2612231845443500, iss-2612241203075793, iss-2612231845474218)
- `abcd implement load --narrow` accepts `-C <dir>` as the first flag after `go test` as a narrow run. (iss-2612160446186779)
- Refusals caused by an unreadable process table now say what the read failed with. (iss-2612230253219571)
- `abcd capture` refuses to disposition or admit a reading item whose reading run never committed, writes nothing and says what to do. (iss-2609012043443066)
- The commit rules abcd gives every repository now say not to push after auto-merge is armed on a merge queue, how to push safely if you must, and to check that the merged result holds your last commit before deleting the branch. (iss-2609181223354098)
- abcd's texts now follow their own rule: a private report from outside the project is the person's to judge, with the facilitator on auto too. (iss-2612261149583745)
- In abcd's own repository, the resolution check now refuses a merge that would reopen a closed issue unnoticed, and names a way out for a branch built from merges. (iss-2612232158296143, iss-2612240200150552)
- `abcd land --review-brief --rests-on <base>` now checks that the delta stands. Where it does not, no form is printed: the refusal gives the reason and names a full review pair as the next step. (iss-2612250053461569)

## [0.19.2] - 2026-12-23

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

Targeted and not shipped in this release, so each targets the next release (`next`): itd-2612041215520761 (targeted `next`), itd-2612041215537886 (targeted `next`).

### Added

- **A provider you connected can review a change.** `abcd land review <provider>` sends the branch's commits, diff and touched files, scanned and blanked first, to that provider in one call and writes a review return that `abcd land --record-review` accepts, naming the provider, the model and the tokens. An answer without a usable verdict records no return and is kept as a file ending `.unusable.md`. Once a return is written, the next step the command prints gives that return's path ready to paste and leaves a place for the other reviewer's return, which the receipt needs too. (iss-2612181439175637, iss-2612192051094410, iss-2612192051165590, iss-2612202008446679)
- **What was queued for you while you were away stays in front of you until you have seen it.** `abcd mode queue --settle <handle> --by <reason>` marks a queued step settled, with what settled it and who did, and takes it off the list of what is owed; settled steps are kept whole in a file of their own, also where an older abcd writes the record, and `abcd mode --list` and `abcd mode back` list them. (iss-2612081031527100, iss-2612230335150347, iss-2612230335181709, iss-2612230335178826, iss-2612222328502032)
- **An away record an agent's session closed waits for you.** Its steps, hand-backs and stops, who closed it, and any top-level folder of the home folder found missing since the mode was set stay on show until you run `abcd mode back --ack` in your own terminal. A record that v0.19.1 closed with steps still open waits for `--ack` too, where this version had written an away record before. (iss-2612222328489228, iss-2612201912320408)
- **A held decision can be answered with keep.** `abcd decide --reviewed <dcn-id> --keep` withdraws the decision and keeps the earlier rule, and names the plans that need rework; `abcd intent ready`, the build and its `--auto-plan` start refuse a plan that still cites the kept decision as in force, until each mention is reworked or marked `(kept)`. (iss-2612162232239900, iss-2612170545116524)
- A release whose plugin catalogue has not been moved to it yet is named in every session: `abcd status` and the status block at the prompt say so, with the command that moves it. (iss-2612222305158750)
- **`abcd experiment` tries your repository's check before you pay for a model comparison.** After your yes, where that check scores the tries, it runs it once on the starting commit, in a fresh copy, and where the check fails it shows why and asks whether to go on, with nothing recorded or paid. The check runs on a search path without the checkout's own folders or a virtual environment's programs, and a check found only there is refused when the run is planned; a project installed in editable mode and reached another way is still the one tested. (iss-2612231233322258, iss-2612231240421984)
- **A stopped call costs a comparison no more than its try limit.** In `abcd experiment` and `abcd lab matrix`, a call that reports its cost only at its end holds five times its declared price, never more than what is left of the spending cap, and the plan of an experiment shows that amount as the try limit. A copy run through `opencode` starts no sub-agents, whose spending the cap could not count. (iss-2612231240445936, iss-2612222330295177)
- `abcd experiment` scores a try whose builder installed packages, where the repository's own check scores it: what the starting commit's ignore rules name is left out of the copy the check runs in, and a link that cannot be carried is named on the try. The check has to install the packages it needs itself. (iss-2612231233302222)
- The tokens-per-second row of `abcd experiment` is read from the oMLX server's own status page, for a server on the same computer. (iss-2612180845005932)
- `abcd launch` times each phase of a release cut into a log in the main checkout's local tier, and `abcd reflect` shows the cut's timing beside the previous release's. (iss-2612170911480630)
- In abcd's own repository a dependency bump lands as the dependency bot wrote it, with no person or workflow re-authoring it and no App or secret to set up: the attribution gate admits the bot named in `.abcd/config/dependency-bot.conf` on a commit that changes only the files declared there, and the check's log names the clause a bump outside that bound broke. (iss-2609221820487644, iss-2610241414105439, iss-2612022151029279)
- A list drawn in a terminal without UTF-8 names the arrow keys as UP/DOWN in its key line. (iss-2612161522224382)

### Fixed

- **The Linux program for Intel computers no longer needs the system's C library**, so it is built to start on Alpine, Ubuntu 20.04, Debian 11 and RHEL 8, and so is the relay for live brief sessions, which runs on Alpine; no container was started to confirm it. **Whoever runs a relay updates abcd, runs `abcd session blueprint` again and deploys what it writes**: a blueprint written before keeps the old program, and so does `--release` with v0.17.0 to v0.19.1. On Intel Linux an account only a directory service knows is now found through `HOME`, as on ARM Linux. (iss-2612231755414354)
- **The plugin has longer to install its program on a slow connection.** A download at session start has 200 seconds and one before a command has 540, and a download cut short is reported as a slow connection, with the terminal installer as the other way. A message no longer starts a download: after a plugin update in the middle of a session, the next command installs the new program, not the next message. (iss-2612231250144846)
- abcd accepts its own program up to 256 MiB, the limit a release download has, instead of 64 MiB. Above the old limit `abcd ahoy install` from the plugin would have refused, and would have called an abcd command already on PATH one that abcd does not own; no release has been that large. (iss-2612231913489362)
- **In a live brief session, edits in flight when the connection drops are sent again.** The page keeps its own updates until the relay is shown to hold them and sends the rest on the new connection, so the other members keep seeing that person's edits. The editor refuses a paste, drop or replacement too large for one message. (iss-2612230851076274)
- No provider is sent the audit of a single intent any more, since such a call carries none of the delivered work: where a provider is set for it, `abcd intent audit` and `abcd intent audit --owed` exit 2 with the reason and the way to run the audit in the host, and `abcd spec close` warns and leaves the audit owed. Check by hand any audit a provider has answered since v0.12.0; none is opened again. (iss-2612231616037984)
- A failed intent audit now holds the next release: the owed check stands on an open issue the release gate stops for, and a new major or critical issue is filed where none does. (iss-2612230855394059)
- `abcd intent audit ingest` checks the whole verdict before it moves any issue, and puts the ledger back when a later write fails, so a refused verdict no longer leaves the audit's issue resolved. (iss-2612230855393071)
- `abcd checklist add` and `set` refuse and write nothing when the checklist files that exist cannot be read, instead of starting a new list over them. (iss-2612210147010741)
- `abcd disembark pack` over an existing lifeboat names every file it would lose, be it later output, a file you added anywhere in the folder or a packed file you edited, and is refused before anything is written; `--replace` goes on and reports what it removed. (iss-2611040555097951, iss-2612230334326772)
- A `.DS_Store` file that the macOS Finder leaves in a packed lifeboat no longer makes `abcd embark` refuse it. (iss-2612231331463721)
- Listing the stored session transcripts reads only the top of each file, so `abcd history list` and the first prompt after a sub-agent ends no longer load every transcript into memory; a transcript whose record cannot be read is stored again. (iss-2612230106465882)
- The README's first-issue step works as written: it uses `abcd capture` in a terminal, names the install that needs, and says that the plugin command files the issue in a worktree and reaches your checkout once merged. (iss-2612230107098662)
- For a day after `abcd update` or `abcd update --check` finds a release waiting for the plugin catalogue, the session-start line, the board, `abcd ahoy` and `abcd --version` say that the release waits and that `abcd update --check` looks again, instead of sending you to `abcd update`. (iss-2612230109231012)
- Typing at a plain choice keeps the answers whose label starts with the text, and only where none does those that hold it, so typing `n` leaves the no and not a yes that has the letter somewhere in it. (iss-2612161445239288)
- While the facilitator is on auto, `abcd mode queue` needs `--act` with the class of act that only the person may approve, and refuses a step without one, naming `abcd decide`, so questions the session should settle itself no longer wait in the person's queue. (iss-2612201903496156)
- While you are away, the stop check no longer holds a session on work it cannot move: a branch its checklist dropped at the current tip is not owed but still named with its unpushed commits, a preflight waiting for a free place at the load gate counts as waiting, and a pull request in conflict whose merge is already made locally is owed only the push. (iss-2612162309243963, iss-2612210144375158, iss-2612171158295485, iss-2612201349482069)
- While you are away, a scheduled wake with a long prompt, a wake already queued by the host and a message from a sub-agent are no longer taken for you typing, so the session does not put questions to someone who is not there. The first thing you type after such a wake may not be read as your return either. (iss-2612230531552747, iss-2612230909303468, iss-2612231001538106)
- While you are away, the agent is sent the full away text once and then one line naming it until the text changes, the conversation is compacted or, by default, the 15th prompt comes round. That leaves more room for the repository's own rules; `abcd mode --list` prints the text. (iss-2612230853209315)
- `abcd drain --drive` refuses to start, before anything is reserved, where the repository's make file cannot hold the `preflight` target every lane lands through; where it cannot tell, its plan says so and why. (iss-2612231233281485)
- When a tool or folder the preflight uses changes during `abcd drain --drive`, the drive looks again and, if the change stands, ends and names what changed and where, with the lane kept for the next drive, instead of building later lanes that cannot land. (iss-2612231314278808)
- `abcd drain --drive` asked to stop after the lane ends at once when it is waiting on a rate limit with no lane in progress, instead of starting one check of the limit after another. (iss-2612230002579885)
- A lane handed back during a sync round or a preflight-fix round is recorded as handed back, with its reason, as in every other round. (iss-2612230824572484)
- A lane's brief names every later decision that mentions one it quotes, says when a review withdrew a decision, and gives a cited ADR's status and replacement; an intent's lane is also told when it may hand the work back. (iss-2612222313424910, iss-2612222313445941)
- A drain's summary, and a drive's line on a stuck lane, name the pull request the lane left open, or give the command to look for one where no number was stored. (iss-2612230919375219)
- The lines of a drain, a drive and a build quote what an agent, git, a hook or the forge wrote, and a drain's summary says whose words they are, so they can be told from abcd's own. (iss-2612230902049844, iss-2612230954323343, iss-2612230950510254)
- The pull request of a build or drain lane has a plain title, `fix:` or `feat:` and what changed, with no record id, and its body declares each issue it names, so the pull-request text check no longer refuses it. (iss-2610080546203039)
- A lane rebased during a fix round lands with its resolution pointing at the rebased commit, and is refused, naming the stale commit, where no commit carries the same change. (iss-2610080243358597)
- The count of review findings on a lane and the cap on fix rounds read the same section, also where a heading in it is indented. (iss-2612191313450933)
- A drive that passes a run over because the list of running processes cannot be read says what the read failed with. (iss-2612140550345757)
- `abcd implement load limit <key> --reset` works on a run limits file that does not parse: it replaces the file with one that sets no limit and says so. (iss-2612130557348586)
- `abcd lab matrix` and `abcd experiment` hand a try to a reviewer only where every file it changed outside the `.abcd` folder, and not ignored by the starting commit, can be shown; any other try stands as not reviewed, naming the first file left out, instead of under no defect found. This matters most in projects not written in Go. (iss-2612231711395455)
- The lab matrix report no longer overstates how far the judges agree on the order of copies: judges ranking at random read about zero. (iss-2612230850568674)
- The lab matrix report counts the cost and tokens of copies that failed, and says at least where a copy did not report all it spent. (iss-2612230850581213)
- The lab matrix report names a copy whose last turn was stopped at its harness's output limit. (iss-2612160134088532)
- A model comparison (`abcd experiment` or `abcd lab matrix`) starts `opencode` only with a key that abcd hands it, and otherwise refuses and says how to store one; a model server on your own computer still needs none. (iss-2612170927133953)
- `abcd launch ship` and `abcd launch --dry-run` work in a repository that keeps no command snapshot, and the report says a command change was not checked; a repository with no release yet is cut from 0.0.0. (iss-2611060809192132)
- A cut refused for want of a release tag says which commit to tag, and names the newest tag written without the `v` where there is one. (iss-2612231314387684)
- The release workflow that `abcd launch scaffold` writes no longer tags and publishes a version the changelog had already dated when the workflow was merged. (iss-2612231314241501)
- Release tags made by the workflow abcd scaffolds in another project carry the tag name alone as their message, without abcd's name. (iss-2612231314456554)
- The release preview of a binary or application whose listed files carry a version checks that they agree with the primary one, instead of reporting each as an error. (iss-2612231314408650)
- The release preview says when the cut itself does not run the checks it lists, as for a binary or an application. (iss-2612231314423363)
- `abcd launch pin` checks that the release's tag is on the line it is run from, and otherwise refuses before anything is written. (iss-2612230903204068)
- `abcd embargo check --range` searches each commit message both as the commit stores it and as git converts it, and finds an id whatever is written directly before it. (iss-2612230855413629)
- `abcd decide accept` and `abcd decide --reviewed` record the fixed words the person, so no name or login of yours enters a committed decision. (iss-2612041639470699, iss-2612171042587527)
- While nobody is attending, the shell guard reads more forms of quotes and arithmetic as bash and zsh do, and refuses as unreadable the forms it knows the two to read differently, to be written in a plainer form. (iss-2612160630472491, iss-2612141004131844)
- A commit hook that runs `abcd lint outbound` through an unquoted `${name}` is recognised, so `abcd ahoy` no longer says the check is not wired. (iss-2610152204590878)
- The implement loop looks up the home folder once for each run state it masks, instead of again for every entry in it. (iss-2611070737220024)
- abcd's own race test stage splits the tests that must run every time across its test processes as it does the rest; the time saved has not been measured. (iss-2612230009226782)

## [0.19.1] - 2026-12-17

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

Targeted and not shipped in this release, so each targets the next release (`next`): itd-2612041215520761 (targeted `next`), itd-2612041215537886 (targeted `next`).

### Added

- **An unattended run is no longer left waiting on a confirmation nobody is there to give.** `abcd agents held` names each sub-agent tool call that has gone past its limit with no result, with the agent and the command, and `--watch` keeps reading for the session that dispatched the agents; while nobody is attending, the guard refuses the command shapes a host holds for a person's confirmation, naming the plain form to write instead. (iss-2612011407194598)
- **A lane finished by hand no longer leaves a drain stuck.** `abcd implement adopt --pr <number>` records a pull request opened outside the loop as a stuck lane's landing, after proving it carries the lane's work, so the drain moves on; the drain's next line names the command, and a discard ends an adopted lane without touching its pull request. (iss-2610261739363732)
- `abcd launch receipts write` writes each gate's release receipt from its reviewer's return, computing the manifest hash, the policy and `carriedFrom` itself, and keeps a receipt only once the release gate admits it, so no receipt is assembled by hand at a cut. (iss-2612130843500460)
- A docs review owed is reported ahead of the cut: once a merge on the default branch has touched the brief, the commands or the docs since the commit the docs-currency review and the brief cross-check last read, the facilitator's board warns that a review is owed and names `abcd launch receipts --carry` with that commit, and the cut's report, its dry run and the launch preview add a docs owed line for HEAD; it is a report and never a refusal. (iss-2612130843507901)
- The retrospective is the cut's closing step: the launch page's release day ends by running `abcd reflect` and filing the result with `abcd reflect write`, the cut's last line names those commands, and the board names each release that shipped an intent and has no retrospective, newest first. (iss-2612130843545293)

### Fixed

- **A drive survives a hand update of the main checkout.** `abcd drain --drive` takes in a hooks file changed to the bytes the tip of origin's default branch holds, re-recording its hold and every held run's configuration, also at a restart; any other change keeps the drive waiting and naming the change instead of ending it. (iss-2612131638030281)
- **A role run through the `opencode` runner reaches its own brief and receipt.** Every such run, pinned or not, starts under a configuration sealed for it that allows the folders of its own brief and receipt alone, and any other refused path reaches the model as a tool error instead of ending the session. It is shown on a stub model; a run on a real local model is still owed. (iss-2612160104546713)
- The model matrix records a copy whose launch was refused or ended by something apart from its model as not started, with the reason, and never scores it, reviews it or counts it in a rate; copies an earlier run scored read as they were scored. (iss-2612160134060530)
- A drain writes one `handed_back:` line on the open issue for a user-visible hand-back, for a person or the technical facilitator on auto to decide; it no longer promotes the issue into a draft intent, and mints no draft and no issue. (iss-2612161143570676)
- `abcd update` and `abcd update --check` hold a release until the host plugin catalogue on the default branch names that release's archive with the sha256 the release publishes, failing closed when the catalogue or the digest cannot be read; while held, update installs nothing and says what the release waits on, so the binary and the plugin are not left on different releases. (iss-2612131157019899)
- `abcd update` refreshes the host's copy of abcd's marketplace before it levels each plugin copy from it, confirmed with the levelling or run under `--yes`, and runs no plugin update when that refresh fails, saying so; the host no longer answers that an older version is already the latest. (iss-2612131308578377)
- The guard allows a line that sources a stock uv or virtualenv bash activate script and then writes a relative file, such as `source .venv/bin/activate && pip freeze > requirements.txt`: an activate script filled as either tool fills it is read as one that sets PATH and cannot change the shell's directory, and an edited copy is judged as before. A source inside a `bash -c` or `zsh -c` string is judged as one on the line is. (iss-2612130631094297)
- A start of `abcd drain --drive` that the person stops with Ctrl-C ends as stopped, not refused: a git command the start was running that died of the interrupt is read as the stop, the state records a stop by the person, and the stop notice names the step the drive finishes first. (iss-2612131550010961)
- `abcd land` reads the review receipt before it announces or pushes: in auto mode declared by the repository, a head no standing receipt names is refused with nothing pushed, saying the review pair must be recorded with `abcd land --record-review` first, or the branch pushed unarmed with `--no-enqueue`. (iss-2612130843513687)
- A question at a terminal counts an answer only once it is on screen and can be read. At a question that approves a change, letters move nothing: the answer is chosen with the arrow keys or its number, and Enter takes the highlighted answer. (iss-2612161108112883)
- The shell guard's pull-request mention check warns when a body it read whole names an issue id it does not declare, even where the title is a command substitution it cannot read, naming the id and the declaration line to add. (iss-2612152303037818)
- The guard's refusals for an agent running `abcd needs add`, `register` or `waive` say what each act records today, and no longer state the PATH placement of registered programs as current behaviour. (iss-2612130843524194)
- A shipped intent's next move, on an ingested fidelity review whose verdict left a check owed, names the owed check, the issue carrying it and the re-emit for the re-run, instead of saying nothing is left to do. (iss-2610262033235782)
- The launch page's list of release failures names a test failing after the ship pull request merged: nothing was tagged, the version is still free, the way on is a re-run or a fix whose merge re-runs the release, and installs keep the previous release meanwhile. (iss-2612040958346494)

## [0.19.0] - 2026-12-13

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

Targeted and not shipped in this release, so each targets the next release (`next`): itd-2612041215520761 (targeted `next`), itd-2612041215537886 (targeted `next`).

### Added

- **Setting abcd up is short, plain, and finishes.** `abcd ahoy install` checks the basics first and, when git, a repository or an agent harness is missing, stops before any question with one message naming it; otherwise it shows one plan screen counting the changes it would make in each place, the defaults it takes and the questions that follow, with `?` listing every change and every default with where to change it, and asks once: proceed, customise or cancel. Each step only a person can approve (the abcd download, the shell settings, the commit checks, the status line, the commit identity, a missing tool) is its own one-line question, with `?` showing the whole explanation; abcd is put on the PATH before the status line is offered, a fresh account with the suggested answers is asked at most six questions plus one per missing tool, and the run ends on a three-part report (done, needs you, next), with `--details` for the full record, or on one line when nothing is left to do. A `go run` of the checkout being installed counts as current, so setup from a source checkout works as it does from a release. **Breaking:** an answers file that answers an `approve.<category>` id an earlier release asked for, such as `approve.config-change`, is refused with exit 2 before anything is written; answer the plan screen with `approve.plan` (`proceed` or `customise`) instead. (itd-2610240823055889)
- **Gemini on Vertex AI with a Vertex key.** `abcd ahoy connect <provider> --api vertex --project <project> --model <model>` (the location is `global` unless `--location` names one) keeps a Vertex AI API key in the home `--home` names (the keychain, abcd's key file or an external pointer; never `none`) after one small verify call, and writes nothing when that call is refused; `--model` is required, since a Vertex key cannot list models. The typed judgements and cold-reading roles routed to that provider then call Gemini on Vertex AI, sending the key only in its own header to Google's Vertex address, and each receipt names the model and counts its tokens, with cost recorded as not reported. A runner route to a Vertex provider is refused, and provider blocks that name no `api` behave as before. (itd-2612081243126597)
- **The live drive screen is redrawn.** `abcd drain --drive` shows its plan as a tree ending in a bold Start? with key hints, ticks off its start-up steps, lists the lanes with the selection always marked, draws each stage in its state's colour with grey times, folds repeated actions, asks on `q` whether to stop all lanes, shows help on `?`, and opens a scrollable log on `l`. (iss-2612111336023920)
- **More falls to the technical facilitator on auto.** Under `facilitator.mode auto`, as origin's default branch holds it, embargo triage takes a verdict recorded as the technical facilitator's, and the away list and the drain's hand-backs follow the mode. The new `abcd guard settings` advises whether a staged `.abcd/config.json` change is stricter, so an agent may commit it under auto (it advises only; nothing enforces it when the change lands), and the new `abcd implement load limit` moves a load limit only the safer way, in run state, lapsing after a day, with every reader of a limit taking the safer of it and the person's own value. (iss-2612111730242945)
- `abcd ahoy connect` ends a successful setup on a short screen: ready, the model that answered and how fast, one line per use, and the `--use` command that changes them; the routing detail stays in `--json`. (iss-2612111654587344)
- The bundled `ANSWERING` rules domain tells an agent asked for a command, or for any text the person must paste or type, to open its reply with the whole command in a code block every time rather than point back to an earlier message or a file, and recalls on asks such as what command, what do I type or what should I run. (iss-2612090713298632)
- The shell guard reads where each command on a line runs through one walk: a `cd` inside a group or a substitution holds only in its own shell, and a glob, a leading dot included, is read by one rule for the line and for each word. (iss-2612102229418962)

### Fixed

- **A drive carries on with the version it started on.** `abcd drain --drive` runs every stage, hook and abcd call from a private read-only copy of the binary it started from, so an update, a relink of the checkout's build or a newer dogfood build no longer stops it hours in; about hourly it says once, in a grey line on its screen and in its log, when the abcd it would start on now differs, with the command that starts it again, and `abcd update` names every live drive started from the file it swapped, with its restart command, and refuses nothing. (iss-2612111459330396, iss-2612111527027414)
- `abcd build` re-reads the spec when it resumes an intent's run: a lane on a step since marked landed that holds no work is dropped, with its clean worktree and branch, the next unlanded step whose needs are met opens, a lane with work is kept, and a run left with nothing to build finishes and says so. (iss-2612111527169883)
- Every record writer (`capture`, `intent`, `decide`, `spec close` and the index generator) refuses an agent session's write in a main working tree whatever the number of live sessions, with exit 3 and the `abcd ahoy worktree add` command, and the guard hook denies the host's file tools a record's path in a main checkout the same way; a person at a terminal is still held only to the two-session count. (iss-2612111035265445)
- On Linux, suspending a drive stops it before its paused lanes are resumed: the stop is sent to the thread that asks for it, so the resume runs only after a continue. (iss-2612100530165558)
- When a settings or pinned-binary check stops a lane after its landing preflight passed, the drive says the preflight passed and names the check that stopped the lane, instead of reporting a failed preflight. (iss-2612111459402750)
- The sweep at the end of a drive prints one line of counts and the command that lists every row, instead of one line thousands of characters long, and is skipped, with one line saying so, while the machine's load is at or over the load gate's limit. (iss-2612111459412366)
- A lane the drive takes up again draws the stages it had already passed as done, not as still to come. (iss-2612092211102670)
- Runs started within the same second are listed in the order they were started, so a handed-back run is no longer listed after the newer runs that carry its issues, reported live once superseded, or resumed by `abcd build`. (iss-2612121925217991)
- `abcd ahoy connect` trims white space at either end of a pasted or piped key and says so in one grey line, so a key copied from a cloud console is no longer refused; white space inside a key is still refused before any call. (iss-2612111650057157)
- A verb's own `--help` is drawn in the CLI output style within 80 columns, with a short phrase per flag and a Run line naming `abcd explain <verb>`, which carries the full sentence, each flag's whole help and the long help. (iss-2612081045144420)
- `abcd implement outage`, `abcd implement step --run` and `--discard`, and `abcd mode queue`, which the drain move and mode summaries name, print in the same summary frame as those summaries. (iss-2612071743154964)
- The issue-resolution check's RS004 refusal explains why a `Refs:` or `Resolves:` line was passed over when it lists an issue beside a decision id (`dcn-`), as it already did beside an intent, ADR or spec id. (iss-2612111000540232)

## [0.18.3] - 2026-12-11

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

Targeted and not shipped in this release, so each targets the next release (`next`): itd-2612041215520761 (targeted `next`), itd-2612041215537886 (targeted `next`).

### Added

- **`abcd drain --drive` works through the ledger from a plain terminal.** With no host session it says what it will do and asks once, then judges each eligible issue, opens its lane, runs its checks behind the load gate and lands it, one line per step, on the person's own subscription login walled off from their own setup; it stops at the cap, when nothing eligible is left, or on Ctrl-C, says what it left and how to resume, and hands back what it cannot finish with the reason. (itd-2610222215485265, iss-2610222000271964)
- **The fidelity audit loops toward acceptance.** When a build's audit returns not met or undecided on a criterion, a fix round starts with a fresh implementer briefed on those criteria and the audit runs again, bounded by the pace rule's fix-round count; when the rounds run out, or the auditor judges a criterion unmeetable as written, the lane stops with the verdict unachievable, and an audit with no readable verdict starts no fix round and is named in the run's summary. (itd-50)
- **Short summaries at a terminal.** `abcd --help` fits in 52 columns with a short phrase per verb and flag (the full sentences stay behind `--help --agent`), and bare `abcd`, `abcd rules`, `abcd rules <DOMAIN>`, `abcd lint docs`, `checklist`, `lab`, `embargo`, `banlist`, `agents`, `memory`, `mode`, `dashboard`, `inbox`, `site`, `implement`, `reading`, `library` and a plain `abcd drain` move draw a short summary in the same style, with the full rows behind `--list`, `--full` or a `list` sub-verb (`abcd memory list`, `abcd banlist list`), or in `--json` alone for `site` and `reading`, as each verb's help says; `abcd decide --list` counts first and shows 20, with `--all` for the rest, and every `--json` output is unchanged. (iss-2612071542595793, iss-2612071607334301, iss-2612071603575916, iss-2612071607166174, iss-2612071609249001, iss-2612071558494607)
- `abcd mode --list` prints the steps queued for the person, with their times, under their own heading, and `--json` carries them as `away.steps` beside the count. (iss-2612080930513119)
- A waiting mode set by an agent's question is reset to managed at the next session start once the asking session is gone or is the one starting, so the status line no longer claims a question is owed after a crash; a question another live session holds and a mode set by hand survive, and the status line shows how long the answer has waited. (iss-2609291032194222)
- The prompt router's `--json` envelope carries `recalled_layers` beside `recalled`, naming whether each recalled note came from the project or the machine layer. (iss-2610142220581750)

### Fixed

- A stage write through an in-tree link followed by `..` is now judged as the kernel walks the path, not only as the collapsed path reads, and is refused where the two name different files; the approver's critical-removal check judges it the same way. (iss-2612090408201257)
- Each walled stage now judges the plugins its own start-up report names, through the same check the drive's proof uses, and fails on one that is not the harness's own, so a plugin synced into the drive login after the proof can no longer shape a stage unjudged. (iss-2612081442561075)
- A drive no longer refuses to start when the account syncs plugins into its login: every walled launch and `abcd start` session turns each account-synced plugin off by name before it starts, and one synced during the launch is named as synced from the account with the restart that turns it off. (iss-2612081401038761)
- `abcd capture resolve --commit` refuses a sha that names no commit in the repository, or one HEAD does not reach, naming the branches that hold it, instead of writing a stamp the resolution gates reject later. (iss-2612061106219727)
- A drive no longer stops mid-lane on an edit of the class map or review set in `~/.abcd.noindex/config.json`, which it takes at the next run start as its plan says; an edit of any other member stops it before its next stage, naming every key that changed, and the lane in hand is kept and taken up by the next start. (iss-2612092119094959)
- A drive whose separate login has expired now ends at once on one line naming the profile, the login step and the command to restart, instead of reading the failure as an outage and waiting until its end time. (iss-2612071552382466)
- A drive checks its login before it asks to start and refuses a logged-out profile there, on one prefix; its login refusals name the profile's own directory rather than a placeholder and give the steps in order: run the harness on the profile, type /login and choose the subscription account (a session already showing API Usage Billing is not that login), then /exit. (iss-2612071554438056, iss-2612071554421797, iss-2612071555493218)
- A suspended drive now stops every agent and preflight it leads and continues them on `fg`, instead of leaving its lane running unwatched, and a start against a paused drive names its pid and says `fg` there resumes it. (iss-2612080850202953)
- A long-running drive no longer accumulates defunct child processes: the cache trim each lane's start kicks off is now waited on. (iss-2612080850213227)
- The Go build cache is now trimmed at a lane's start on an account whose `go` lives under its home, where the trim used to refuse that `go` and never run. (iss-2612092210441243)
- A drive started from a dogfood build survives the next merge: it pins the build it runs from, and prune keeps a build a live drive holds instead of deleting it and stopping the drive mid-lane. (iss-2612091906228672)
- A preflight that fails on a lane's own landing commit now opens a fix round on the lane, with a fresh implementer briefed on the failure's output, instead of dead-ending the run so the lane had to be landed by hand. (iss-2612090850190295)
- A lane handed back as stuck or closed now says in its own words how it stopped and what the person can do (finish it by hand in the kept worktree and branch, change the issue's record so a drain opens a new lane, or discard the run), and the drive keeps a note for each user-visible, trust-rule, stuck or closed hand-back, which the person's next drain folds into the issue record. (iss-2612092210544262, iss-2612100701545475)
- A build's code reviewer never steps down to the small model class when the machine's class map collides with the writer's model: the walk stops at default, and a lane no class at or above default can review is handed back naming the classes that collided. (iss-2612092109501194)
- A reviewer return whose model line holds more than a plain model id is refused for that, saying the line names the model alone, instead of being blamed on the writer's model. (iss-2612081036121053)
- On a machine that runs agents on a subscription alone, `runner.claude.model` naming the harness's own vendor is kept when the configuration is read, so a drive's implementer model can be chosen there. (iss-2612081002083867)
- The drive screen says what the drive is doing: each judge names the issue it judges and what it answered, on the screen and in the log; until the first lane is taken the status bar names the stage in place of a bare 0/0; and the header labels its issue count as eligible, so it no longer reads as the whole ledger. (iss-2612071601127378, iss-2612071558445690, iss-2612071554256792)
- The drive's opening lines are short: after the yes it gives the drain in short facts with local day and clock and the approval-prompt notice in one line; the plan's cap line names the cap of the drain in progress with its lanes left; and the first Ctrl-C's notice comes before the stop takes effect, in one or two short lines. (iss-2612071558432120, iss-2612071552396111, iss-2612071556025819)
- The drive's evidence lines say in plain words what each kept file holds, and a harness installed under its version number reads as harness and that version instead of a garbled error. (iss-2612071554240041, iss-2612071554233459)
- The drive screen's redraw timer stops when the screen closes, including when the drive's loop panics, so no draw outlives the drive. (iss-2612081134254672, iss-2612090343325344)
- When copies of abcd differ, the board, the ahoy copies list and the session-start line say it once: which copy is behind, `abcd update` as the one step, what the host's /plugin update reaches, and that a new session loads it; and no copy the committed settings enable is named as a gap to uninstall. (iss-2612071545176474, iss-2612071545165317)
- The record page and the board for a ready intent and its open spec name the first step not marked landed and give `abcd build <itd-N>` while one is left, offering `spec close` only once every step is landed; a bundle's shared spec still gives `spec close` whatever its steps say. (iss-2612071605438809)
- `build next --until-empty` moves past a pick waiting only on a person's merge, reading that state the same way the drain does, instead of stopping after one pick. (iss-2610111014218303)
- With the facilitator on auto, the away route says auto grants landing the agent's own finished work once the landing gates pass, instead of listing it as waiting for the person, and the off-profile warning says it is not a stop and the session carries on. (iss-2612080902589719, iss-2612081019440872)
- `abcd land`'s refusal of a review receipt's verdict line names the accepted form and quotes the line it read, and the verdict written with at and the sha now counts as the same verdict. (iss-2612080930497114)
- The sweep's listing keeps the origin row of a branch under a reservation prefix that the reservations half does not list, instead of dropping it from both the text and `--json` output. (iss-2612061251459532)
- `abcd ahoy connect` given a key now reports a 401 or 403 from the provider's model list as the service refusing that key, naming the usual causes, instead of saying the list needs a key. (iss-2612081237070593)
- A lifeboat's per-file size cap now covers every regular file, the manifest-excluded layer included, so `abcd embark probe` refuses an oversize file anywhere in the lifeboat as documented. (iss-2611060809535371)
- `ideate record` refuses a verdict composed under another `prompt_version`, the written verdict states its version, and the ideate page's version moves to 1.1.0 to match the protocol it describes. (iss-2611211025072947)
- Bare `abcd reading` says each manifest carries its own position's exclusion rows, instead of claiming all 40 rows are asserted into every manifest. (iss-2611040555387360)
- The release runbook names v0.15.0 as the first release the pinned provenance checks accept, and says what to do for an older one. (iss-2610161411595610)

## [0.18.2] - 2026-12-06

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

Targeted and not shipped in this release, so each targets the next release (`next`): itd-2612041215520761 (targeted `next`), itd-2612041215537886 (targeted `next`).

### Added

- **Every copy of abcd on a computer is listed and compared.** `abcd ahoy`, the version line, the board, and `abcd update` list the plugin at user scope, the plugin at project scope, the binary on the command path, and a build from source, each with its version and a mark on the copy answering, and name the one step that mends each copy that differs. A session that starts on a copy older than another installed one shows the person one line naming both copies and that step. After the person's yes, `abcd update` brings each plugin copy level with the host's own scoped update command and reads the host's record again. The comparison reads the disk only, so it says that the copies agree or differ, never that they are the newest. (itd-2611251834407931, iss-2611251739422396, iss-2612041806020876)
- **A drive's terminal output reads at a glance.** `abcd drain --drive` opens with at most seven short lines, its question among them, each kept short enough not to wrap in a window of 50 columns or more, and `?` at the question shows the full plan. While the drive runs at a terminal, each issue it finishes, hands back, or sets aside takes two lines, a card of at most five lines shows the lane in hand, a key bar names the keys that work, and a status bar on the last row gives the drive's state, how far it is, and how many issues are the person's. Marks and words carry every state and colour repeats them. Where the output is not a terminal, the drive writes plain lines with whole ids and no control codes, and the log keeps the full sentence of anything the person may have to act on. (itd-2611141610192096)
- **A drive keeps its own pull requests and its own checkout moving.** When the merge queue removes one of the drive's pull requests, the drive arms it again, up to three times at one head, and says so on one line; after that it hands the lane back, naming the check and the command that re-runs it. At its start and between lanes the drive fast-forwards its own checkout to the default branch when no dirty path an incoming commit changes and no lane in progress stands in the way, and otherwise writes one line saying what blocks it, which `abcd implement status` names. That checkout line goes once the drive reads as stopped, and a drive state file whose checkout block names a kind this abcd does not know drops only that block, with the status saying why where the line would stand. (itd-2611141610201875, iss-2612051000577109, iss-2612051001121350)
- **abcd's verbs print their text in one shape.** Drain, capture, decide, intent, spec, record, the facilitator board, ahoy, sweep, status, peers, launch, lint, disembark, and the bare group verbs draw their text through one shared layout: a title block, short warnings, one count per line with its context beneath, commands whole, and at most 52 columns. (iss-2612042309077416)
- **abcd's own forge branches live in one `abcd/` folder, and `abcd ahoy remote` protects them.** Reservations, status, and the spot-check record use `abcd/reserve/`, `abcd/status/`, and `abcd/spotcheck`; this release writes only the new names and reads both the new and the old ones, the sweep, the guard, and the pre-push hook cover both, and a branch named `abcd` is refused. `abcd ahoy remote` audits and applies three more rulesets, abcd: spotcheck branch, abcd: reserve branches, and abcd: status branches, the reserve one bypassed by the App declared in `github.app_id`. (iss-2612021256509107)
- **The race gate can admit more than one race run of an account at once.** A machine setting, `load.race_runs`, read as `load.preflights` is (1 by default, 2 at most, never from a repository), sets how many race runs of one account the gate admits, and each race stage's `-p` is divided among the live race runs. (iss-2612050804534648)

### Fixed

- **The plugin marketplace names a release's archive only once it exists.** `abcd launch ship` leaves the marketplace entry on the previous release's archive, the release gate accepts that pin, and the new `abcd launch pin` moves the entry only once the release serves its archive and checksums, so a plugin update does not fail with a missing archive while a release is being published. (iss-2612040956085416)
- **A JSON file, payload, or request body that abcd reads as one document is refused when anything but whitespace follows it**, such as a second document or a stray `}` or `]`, so what is read is exactly the one document written. A committed `.abcd/guard.json` with content after its document is read as malformed, and the guard falls back to the bundled defaults until that content is removed. (iss-2612030733351684)
- A drain does not wait without bound on a git process that never finishes starting: a start still pending when its context ends or after two minutes is abandoned, one that succeeds late has its process group killed, and the drain's read of origin then answers the fetch time as unknown. (iss-2612022354309162)
- `abcd capture` says, on stderr and as `holds_cut` in `--json`, that an open major or critical record holds the next release cut until it is fixed, wontfixed, or deferred with `capture defer`, and `abcd launch --dry-run` lists the cut's blockers by id, or says there are none, so the refusal is not first met at `launch ship`. (iss-2612060937498377)
- `abcd land`, before its gate and push, fetches the default branch and refuses a branch that no longer merges with it, naming the conflicting paths; offline, or where the merge cannot be computed, it warns and goes on. For maintainers, `make preflight` makes the same check as its first step, so an hour of gated runs is not spent on a branch the queue will never test. (iss-2612060710383977)
- A preflight waiting at the load gate gives up its place, with a `LOAD GATE: GAVE UP` line, once its checkout's HEAD moves or its tree goes dirty, since that run can no longer mint a receipt, and a running preflight stops before its next stage on the same check, so later waiters are not held behind it. (iss-2612050806308979)
- `abcd lint outbound --label pr-body` runs the pull-request form of the RS004 issue-resolution rule, and warns of an HTML comment outside a fenced block, which the rendered page hides but the gates read; the shell guard warns of one too, as `forge-text-comment`. (iss-2612052215175468)
- `abcd update` compares the installed binary with the latest release before it asks: an already-current, verified binary is reported up to date with exit 0 and no question, and the question, asked only when a swap would happen, names both versions. (iss-2611101258315374)
- `abcd update` prints the short form the other verbs use: the title, the current version, and a checking line the answer replaces, then one line with a grey line beneath that says verified. The download progress is erased when it ends, and the path, origin, digest, and signer move to `--verbose`, with `--json` unchanged. (iss-2612041751367581, iss-2612041752017561)
- A plugin root's staleness is judged against the version its own `plugin.json` names, whichever plugin data folder the environment names, so one binary in one root gives one answer, and abcd's download record is called a download record rather than the manifest's pin. (iss-2611251806207803)
- A drive starts fewer git processes: each comparison of what it holds lists each environment's settings once and reuses the answers that follow from that listing, reads the repository layout in one call, and starts no read of `core.sshCommand` for the person's read-only asks. (iss-2612031247307145)
- The time the board shows a drive running until names its year when that is not the current year, so a wait ending next year does not read as a date in this one; the time since which the drive's checkout line has been held back is worded the same way. (iss-2612051001081579)
- The project-site workflow stages the Pages artifact in its own job, which the deploy job needs, so the deploy finds the artifact after its upload has settled, and one retry covers a transient Pages failure; the workflow template managed repositories get carries the same fix. (iss-2612040724562686)

## [0.18.1] - 2026-12-04

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

### Added

- **A release cut takes the default branch as it stood when the release was reserved.** `abcd reserve rel-<tag>` notes origin's default branch as the cut's freeze, kept until the reservation is released, and `abcd launch ship` names the freeze and the time since it and refuses a roll based on any other commit of the default branch unless `--refreeze <reason>` says why. (iss-2612022218224985)
- **A release cut's docs reviews run before the roll, so the roll happens once.** The receipts protocol `launch ship` prints runs both reviews before the roll, the changelog review reading the composed changelog payload, with the practice run (`launch ship --changelog-json <file> --dry-run`) checking it against the cut, so a prose fix edits the payload. `abcd launch receipts --carry <sha>` moves each required gate's receipt to HEAD when no path that gate reads changed since it was reviewed, and names the changed paths otherwise, so a fix re-runs only the review it touched. (iss-2612022218233502, iss-2611060603323399)
- `abcd launch --dry-run` and `launch ship` read the macOS suite's latest verdict that `abcd status` keeps: a macOS job that failed or was stopped on its runner refuses the cut before it writes, and stands for two days until a run passes on HEAD's line; a pass on HEAD or an ancestor from a reading under six hours old passes, naming the run, its commit and its age; and a lost runner, no run in 48 hours, or a missing, stale or unreadable reading warns, naming the reading's age and `abcd status`. The status refresh now also reads dispatched runs. (iss-2612021227080192)
- `abcd land` keeps the preflight receipt it counted, with the run's reuse counts and times, as the landing's report in a per-repository store under `~/.abcd.noindex/landing-reports/`, whether the preflight ran inside `land` or before it. It keeps the report only once origin's URLs read again unchanged, so a head refused because its preflight rewrote them leaves none, and the store keeps the newest 200 reports. (iss-2611211206046947, iss-2612030838336459)

### Fixed

- **A lane runs up to five fix rounds by default instead of three**, and at that cap a lane whose round leaves only minor or nitpick findings lands, filing each as an open issue, while a security, major or critical finding still hands it back. (iss-2612021201375528)
- **The bundled review set is one reviewer per role, at the research class**, where it was two, so a repository relying on the default now runs one reviewer each round; `review.reviewers` runs two, and abcd's own configuration names both classes to keep its pair. (iss-2612021707229946)
- `abcd update news` checks each change that needs the person against this machine and repository, and says it needs you only where the check finds something to do. (iss-2612021704499060)
- `abcd update news --full` draws each release as a summary, what needs the person and then the headline changes, followed by the rest as new or fixed, one line per change with its record id, styled and fitted at a terminal and plain elsewhere; `--change <record-id>` shows one change whole. (iss-2612021706041724)
- A drive's start lets go, for its fast-forward, a run with no live driver or agent that has not moved within a day, saying so on one line and releasing any reservation it still records, and names, for each run that still holds the fast-forward, the act that frees it, so a drive typed in a main checkout behind origin is no longer stuck on month-old run state. (iss-2612022203551074)
- While the person is away, the stop check no longer tells a session to arm its own pull request while another copy is cutting a release and `abcd land` would refuse the arming: it judges the release hold by land's rule, on the reservations as last fetched, and names each release, its holder and until when in one note. A push, a merge-in, failing checks and a conflict stay owed, and when no fetch is stamped or the newest is over two hours old, the arming stays owed and a note says so. (iss-2612021123210747)
- While the person is away, the stop check's owed-work note says a declined tool call stays declined until the person says otherwise and is not to be reached another way, while other owed work goes on, passing over any item that needs it; the away block carries the same line. (iss-2612022221066637)
- The shell guard refuses every cancel of a workflow run: `gh run cancel` in every form, a `gh api` call to a run's `cancel` or `force-cancel` endpoint whatever its method, and a POST or unfixed method to an API path whose end the line does not fix. The refusal says how to measure the job (its elapsed time, the same job's median and maximum over recent successful runs, its timeout) and leaves the cancel to the person. (iss-2612022221042267)
- `abcd guard check` and the guard hook no longer write a file in the checkout's local tier when they prove a `git worktree remove` line while a reservation with a footprint is live; the proof keeps nothing. (iss-2612020755476787)
- `abcd reserve --admit` on a release reservation no longer refuses when an earlier reservation of the same tag made the branch and the sweep deleted it: a push from that earlier run whose commits this checkout does not hold is passed over instead of leaving the record unsettled. (iss-2612020407049832)
- The one-line help of `abcd guard check` says it writes only a fetch from origin for a merge, the fetch of the default branch it makes to read `facilitator.mode` for a line holding a merge command, instead of saying it writes nothing. (iss-2612020610271797)
- `abcd landings --help` names every exit 2 its command page names, among them more than one commit named and a commit named beside `--since`, `--unattended` or `--reverted`. (iss-2612020610288691)
- The long help of `abcd implement load` and the implement page name every line the waiter prints without `--json`: a waiting line when it starts waiting, when the conditions holding the gate shut change, at the first look to find it shut after a settle line, when the holder of the command hold goes quiet, and every ten minutes while those conditions stay the same; a settle line when it first finds the machine free and at each free look after a waiting line; and a back-off line at each back-off. (iss-2612020631442138)
- The drain page, `abcd drain --help` and the skip-list messages say a held-back issue's skip list clears as the drain ends, and a list a drive carries clears as the drive ends unless its drain is still in progress, when it clears as that drain ends; they also say how a bounded drive ends, that its last empty wait ends the drive at its end time, and what a look pushes. (iss-2612030838386015)
- For maintainers: the pre-push receipt tests build their environment without the clock an outer `make preflight` exports, so a fixture's receipt no longer carries that run's times and `TestPreflightReceiptNamesItsScope` no longer fails inside a preflight. (iss-2612030911418988)

## [0.18.0] - 2026-12-02

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

### Added

- **Verbs that move, rewrite or delete records, transcripts, branches or worktrees now require a dry run first.** `capture resolve`, `capture wontfix`, `spec close`, `history discard`, `embargo triage` and `ahoy worktree prune` take `--dry-run`, which names what the run would move, write and delete and keeps a receipt; for `capture migrate --apply`, `sweep --apply` and `reserve --sweep --apply`, the same call without `--apply` is the dry run. Each real run now refuses with `dry-run/required` unless that dry run of the same call ran within the last 30 minutes over the same state, so a script or agent that ran any of these nine directly must run the dry run first. (iss-2611291649315321)
- **A drive carries on from one command, and says in one line when it cannot.** After an interrupt, with or without a rebuild of abcd in between, typing `abcd drain --drive` again takes up the runs the interrupt left that it may take, the lanes its drain lists included, with nothing else typed for them, and names the act that frees each run it leaves, such as one a live driver elsewhere holds or a person's stop still holds. A lane the drive cannot take is set aside with its reason and the drive opens the next one. One line says whether the drive is working, waiting, stalled or stopped, since when, on what, and the one thing a person can do, or, where there is none, `nothing to do` while it works or waits and `needs a look` while it is stalled or stopped; the drive's terminal, `abcd implement status` and the board's facilitator view show the same line, and the default board its state and until. (itd-2611141610197753)
- A drive's start lets go a run that no drain lists, which it took up and which comes back from its lane still in progress, releasing that run's reservation, so the drain's first move never opens a lane beside a second reserved run the drive does not step. (iss-2611270555396370)
- **A drive names its end before it starts.** The start fixes the drive's end before the yes, seven days on or the repository's `drive.until_days`. Its plan says that a reboot, a logout or a crash ends the drive and names the one command that carries it on to the same end, and that command is printed once after the yes and heads the drive's log. (iss-2611050840353717)
- A drain holds its lanes in work to `drain.in_work_max`, the figure on origin's default branch or `--in-work`, one by default. A lane whose pull request is queued keeps its hold and leaves the count, and the per-person ceiling is the repository's `reservation.max_live`, which a machine may only lower. (iss-2610231127555243)
- `abcd decide accept <adr-id>` sets a proposed ADR accepted and stamps `accepted_by` (the git author name) and `accepted_at` (UTC) beneath its status. It refuses at exit 2, writing nothing, a record that is not proposed, an unknown id or a missing author name. (iss-2610040758569116)
- `abcd history resweep` re-applies the current home-path masking to local records written before it: a dry run by default, and `--apply` rewrites. (iss-2611281909211021)
- `abcd checklist add` and `abcd checklist set` take a repeatable `--owner-ref`, and `set` also takes `--clear-owner-refs` and no longer requires `--state`; each ref is checked by the schema's owner_refs rule. The stop check's note that the checklist is behind names the flag, so it can be cleared through the verbs instead of by editing `checklist.json`. An item's credential stays in the schema only, and the checklist chapter and page say so. (iss-2611040554222004, iss-2611262119287199, iss-2611281550014412)
- The status line has a prompts element: the count of approval prompts the hooks recorded for the repository in the last 24 hours, waiting and refused, absent at zero and switchable in `statusline.json`. (iss-2611300053442453)
- A bundled rules domain, `ANSWERING`, recalls on a question about the project's state, such as where a capability stands, whether it is already built, or who is working on what, and has the agent answer from the record read in that turn, citing a record id or page for each claim and saying when a claim is unsettled. (iss-2611260623136583)
- **Records restate people instead of quoting them.** record-lint's `person_quote` rule and `abcd lint outbound` refuse a line that quotes a person, and the command pages ask for a faithful restatement naming whose words they were. The rule's scan of unclosed code spans is held to a linear cost by a timing test that measures again rather than failing on one slow run. (iss-2611291032489366, iss-2611301329282941)
- The bare board's facilitator line is labelled `facilitator:` and names the mode, which setting decides it and where it was set, then what becomes of a ready pull request; `facilitator.mode` stays the configuration and `--json` key, and no line calls it mode alone. (iss-2610262034286775)

### Fixed

- The shell guard now refuses command shapes the host's own checker cannot read, so an agent rewrites them before the host stops an unattended run for a person's approval: zsh's flagged parameter expansions (`host-unreadable-shape`) on the line, in its substitutions and inside a `bash -c` or `zsh -c` string, named with the portable form, and a shell call whose input names its command more than once. The approval-prompt hook records every shell prompt it sees in `.abcd/.work.local/permission-prompts.jsonl`. (iss-2612010917136757)
- **While the person is away, the host's approval prompt is refused at once** instead of holding an agent for hours on a person who is not there; before, the hook refused only while a build or drain ran for the checkout. The hooks record every refused or waiting prompt, and bare `abcd mode` lists them. (iss-2611290852012305)
- While the person is away, a prompt they type opens a 15-minute window in which that session reads them as present: its questions are checked as when they are present, and its stops are let go when nothing is owed or it holds a wake, instead of being blocked on every reply. Every other session stays away, the window closes on its own, and a wake's prompt or the host's own prompts open nothing. (iss-2611260602137306)
- An intent's open planning question no longer stops autonomous work while the person is away: the build's start check, `abcd intent ready`, the record page and the away block name one remedy, which decides a technical or product question with `abcd decide`, queues one only the person may answer with `abcd mode queue`, and takes the next ready item meanwhile. (iss-2611260602175153)
- `abcd sweep` no longer keeps a clean, merged worktree that ever held a reservation: its own refresh of that worktree's reservation view had counted as a recent write. A dry run now writes nothing into the worktrees it judges. (iss-2612011054490270)
- A process killed while writing a write-once record no longer leaves a short record behind that no later write can replace: the content is written to a temporary name in the same directory and hard-linked into place. Where a link is unsupported or not permitted, the name is claimed empty and the complete file renamed over it, and a kill between the claim and the rename can still leave an empty file. (iss-2611260251214135)
- While the person is away, the stop check no longer names the wrong base for a stacked branch, and so no longer asks for a merge the wrong way round or one with nothing to bring: not for a branch reset to its fork point, not for a branch moved by a reset onto another branch's tip, and not for a newer branch re-cut inside the worktree made for an older one. (iss-2611252043221724, iss-2611291229281838, iss-2612011425290581)
- While the person is away, the stop check no longer holds a session on arming a pull request that `abcd land` refuses to arm: a behind pull request whose branch shares a commit with another not yet on the queue-guarded default branch is named as waiting on its base, and is owed its arming again once the base's commits land. (iss-2611262226253325)
- While the person is away, the stop check judges each check on a pull request by its newest run, so a failed check that was rerun and passed no longer reads as failing; matrix legs that run at the same time under one name are all still judged. (iss-2611270325497482)
- While the person is away, the stop check lets a stop go once its holds on the same unmoved item pass the cap, with the owed reason as the person's line, instead of recording a forced stop and holding the session anyway. (iss-2611291415429473)
- The question check now holds a question for the product thinker to the knowledge floor: each word the floor page lists, such as a branch, a merge queue or a checksum, is a refusing finding naming the plain words to use, unless the question introduces it in one sentence before its first use. (iss-2611252121330106)
- A drive's let-go now records a lane that a killed drain move opened and never recorded, and keeps its holds, instead of releasing a reservation the run still carries; a move writes the drain state before it releases or settles any hold over the network. (iss-2611260523161723)
- A drive's start and a lane's worktree stage fetch origin's default branch themselves when origin reports a tip the repository does not hold, and refuse only a second miss, instead of asking a person to fetch by hand, which a re-executed drive with nobody at the terminal could not do. (iss-2611251741261124)
- When a drive is stopped by a signal and its terminal closes during the stop, the stop's line meets a write error instead of ending the process by SIGPIPE before its last words and the way back are printed. (iss-2611070737186731)
- The hand-back line of `implement step` and `implement receipt`, the `implement record` lane line and the `implement status` run line now name a hand-back with no verdict by its kind (design finding, stuck, closed), never leave the field blank, and print the fix-round cap only for a lane that cap stopped. (iss-2611101318284897)
- The status line's merging element no longer drops from the row on a loaded machine: the prompt hook keeps the default branch's `facilitator.mode` reading per repository under `~/.abcd.noindex/facilitator-mode/`, and the row reads that instead of asking git within its 300 ms share. (iss-2610302057380175)
- `abcd build` and `abcd reserve` refuse an overlapping footprint once, naming up to eight of the live reservations it shares a path with, each with its holder, expiry and up to four shared paths (five for the first reservation named), and counting the rest, instead of one refusal per collision. (iss-2610222359046244)
- `abcd reserve` refuses, at exit 2 with nothing pushed, a `--footprint` value that joins paths with commas and names no path in the checkout, and points at the repeated-flag form; a renewal's footprint still replaces the held one by design, and its warning names each path it drops. (iss-2611260633438543)
- `abcd implement load --wait` prints a waiting line each time what holds the gate shut changes, and after a settle line whose re-check finds it shut, so its log no longer says the machine looks free while the waiter is held. (iss-2610230426248185)
- A successful `abcd build` start prints the eligible row whole after the run's head, so its text output says how far the checkout is behind origin or why origin was not read. (iss-2611211905250368)
- Bare `abcd ahoy` and `ahoy doctor` print the next step for a gap abcd cannot close itself, such as a missing hooks manifest entry, where before the step appeared only under `--json`. (iss-2611252138558553)
- `abcd ahoy install` now says when a prompted answer to the visibility, docs target or oracle backend question names none of the choices, naming the answer, the choices and the flag, as it already did for the deep scan question. (iss-2610121224332411)
- The re-founding lineage question of `ahoy install` now says what each answer does: yes records that this repository supersedes the one named, and no or later registers it as a new project with no link, after which the question is not asked again. (iss-2610241550119108)
- Ctrl-C at a drawn question now says what the asking verb keeps: setup keeps the answers before it, the live brief session verbs record nothing, and `ahoy remote apply` and `site setup` record nothing for the stopped question while the steps before it stay done. (iss-2611302012508724)
- `abcd docs fidelity --apply` is idempotent: run twice, it no longer applies a replacement that begins with its own sentence a second time, and it flags every edit it writes; the gate reads such an edit as applied. (iss-2611040337050157)
- `abcd land --record-review` reads a word followed by a line number or the rest of a file name, such as verdict:52, as a file reference rather than a verdict, so a review citing a verdict record is no longer refused. (iss-2611262200106745)
- The intent store's mint lock waits 30 seconds instead of 5, so a write on a loaded machine no longer fails to acquire it while another holder finishes. (iss-2611050840142097)
- When a due status refresh cannot keep its stamp, from a full disk or a changed mode, the prompt's STATUS block and stderr now say so, instead of starting nothing in silence. (iss-2611051719396028)
- `abcd status --json` and `abcd peers --json` no longer print a `lapsed_at` of 0001-01-01T00:00:00Z for a release that has not lapsed, and `abcd history staged --all-repos --json` no longer prints a zero `oldest_staged_at`; other unset times are dropped the same way. (iss-2611252133341605)
- Home-path redaction now masks the home directory when `HOME` is written with a doubled slash or a dot segment, matching it as written, cleaned and symlink-resolved. (iss-2611270714040589)
- The record slug cap, read by the commit-message hook and record-lint's `record_slug_cap` rule, now finds a record's slug behind a byte-order mark, a spaced key or a leading comment, no longer counts a trailing comment into its length, and names a record over the 1 MiB cap rather than reading it. (iss-2611070737092992)
- `abcd banlist add` accepts a POSIX pattern with an escaped parenthesis followed by a question mark, such as `\(?ar\)?`, instead of refusing it as a Perl-style group. (iss-2610241424131241)
- `abcd lab harvest` accepts a finding's probe citation given by path (`state/probes/<name>/` or `state/probes/<name>/record.md`), as its help says, and the findings scaffold names both forms. (iss-2610141647315978)
- The note that a PATH copy of abcd is older than the plugin's command pages is judged more exactly: it reads the argument hint of the typed sub-verb when no synopsis carries the flag, needs `abcd` as a word of its own, ends an invocation at a shell control operator, and is withheld for a flag the refusing command does define, such as `--open x` passed as one argument. (iss-2610121431244546, iss-2610142319008919, iss-2610142319015643, iss-2611281043117150)
- A bare `abcd library ledger` refuses at exit 2 naming `--list` and the append flags, instead of reporting an invalid record, and a `--flip` below 1 is refused naming `--flip` and its range instead of being read as no flip. (iss-2611040712366155, iss-2611271406524430)
- `abcd implement load` with no `--site` has its own refusal naming the two sites and the waiting modes, instead of speaking of a value that was never given. (iss-2611040712378570)
- The hook-compliance row of launch no longer judges the mode of a file a hook only sources or reads, and now judges every script a hook executes, including one swept in by a manifest's hooks directory. (iss-2610160858232720, iss-2610160924043423)
- The site build names an inlined SVG picture from its page's alt text (an empty alt marks it decorative), and its asset check refuses, naming the asset and the attribute, the raw spellings the page reader would later refuse, such as a single-quoted value or space around an equals sign. (iss-2610241550257430, iss-2611272337581253)
- `abcd site` reports the decision log's publication switch beside the issue ledger's, as a decisions field and a decision log row. (iss-2610150733196835)
- On the live session page, a roster or suggestion change no longer takes keyboard focus out of the open invite card, and on a phone in the guided design each sheet takes focus as it opens and gives it back to the control that opened it when it closes. (iss-2610161904308800, iss-2610161904318905)
- A live session connection the relay closed now ends at its close grace instead of waiting up to five more seconds on a page that never answers the close handshake. (iss-2611271416502555)
- Session naming holds the reserved name across a resume after a person renames the session to exactly that name, and a lock or register failure while recording a person's own title at session start is named in one note instead of lost. (iss-2610152324341567, iss-2610152329329271)
- The index generator keeps a CRLF register's line endings outside its generated markers instead of rewriting the whole file as LF. (iss-2610150749065106)
- `capture promote` no longer doubles the full stop in the draft it seeds when the issue's first line already ends a sentence. (iss-2611251855001172)
- A deadline-bound stored git read ends at its deadline, its git version probe and config read included; the change itself was already in v0.17.1. (iss-2610161207130167)
- The `branches_left_to_read` count and its not-read-yet line in `abcd status` are now held by a command-line test, in the JSON and the plain form. (iss-2610161928586752)
- A dashboard test that could fail under load with a broken pipe no longer does: its fake server reads its configuration before reporting and exiting, as the real server does. (iss-2611042320135958)
- Code comments on the lab matrix re-run's network copy now name everything emptied before the network screen, a hex digest and the field names abcd builds as well as a bare version; behaviour is unchanged. (iss-2611221728031097)
- The identity package comment no longer says a pre-commit hook calls its check, and names `ahoy doctor` and `abcd ahoy --identity` as the only callers; the correction was already in v0.17.1. (iss-2610241549487283)
- `abcd guard check --help` says the guard reads a parameter expansion by the substitution's rule and a value the same line assigns in place, and lists only what a variable the line did not assign carries in. (iss-2610141706042163)
- In the help of `abcd implement load`, the `--wait` line also names make preflights and waiters of any account, memory pressure and the account's hold as keeping the gate shut, and the disk floor as a refusal, and points to the long help; the long help names the reservation renewals among what it writes, says it never waits without `--wait` or `--race-gate` rather than that it never refuses, names the refusal of a home inside another working tree, and says a release reservation is never renewed. (iss-2610141706070227, iss-2610252211480171)
- `abcd build next --help` says that in a checkout with an `origin` remote an intent whose spec's footprint names no packages is excluded before scoring, and keeps the zero footprint score to a checkout without one. (iss-2610251559107915)
- `abcd drain --help` names the hand-back of an issue with no `found_at` before judgement, the finish of a merged lane with a squash or rebase merge named for the person, the dry run's fallback to the checkout's ledger, a lapsed judgement's five-minute cool-down, what a discard needs and closes, and the run lock a lane's start passes over. (iss-2610251559309480, iss-2610251559345278)
- The `--public` help of `abcd ideate record` and its pages now say the verb writes the verdict and a decision record for the person to commit, and commits nothing. (iss-2610251559378983)
- `abcd implement receipt --help` says an issue run's receipt must name the lane's issue in `resolves`, and that a receipt carrying a `handback` in place of `resolves` ends the lane, discarding its worktree and branch. (iss-2610252211466719)
- The help of `abcd implement log` names the load and outage events among those it refuses, and scopes its time and number checks to the events whose rules name those fields. (iss-2610252211483734)
- The `abcd library add --text` help says the value names a file that holds the extracted text, as the verb reads it. (iss-2610252211514146)
- The intent command page calls the grounds check the eighth, advisory row of `abcd intent ready` and `open_questions` the ninth and last, which gates. (iss-2610252214152975)
- The launch page, the scaffold's release-gate runbook template and the launch preview's receipt line name the receipts protocol as the binary composes it: the roll, the receipts naming it, and the captures of any deferred finding committed after them. (iss-2610252214288494)
- The embark page names the three locks its write takes, the ledger's, the intent store's and the spec store's, and says a spec minted at a planned target while the embark ran is a conflict too. (iss-2610252214584503)
- The ahoy command page's argument hint names `worktree [add <name> | list | prune | trim-cache]`, and its opening counts the worktree forms among those that write and those that do not. (iss-2611040554075748)
- The capture page names the sixth state the `record_provenance` rule reports: a reading pointer naming an item whose own `related_intents` names some other record. (iss-2611221756106291)
- The status page's `--json` section names `release_withdrawals`, `lost_withdrawals`, `ceiling` and `drain_in_work`, and says `settled` is the peers listing's alone; a test holds every top-level field of the status and peers JSON to its page. (iss-2611272325440853)
- Small wording corrections: the status and peers pages name only the reservation settings that withhold the ceiling row, the commit-msg hook's record-cap refusal names both its causes, and the reserve chapter says only an `abcd peers` listing or a reservation settles the withdrawals an announcement's holder id frees. (iss-2611280738276995)
- The memory page and chapter scope exit 1 on a refused machine file to `memory add` and `memory remove`; bare `abcd memory` and `memory list` exit 0 and name the file as unreadable. (iss-2611040555321903)
- The report chapter and the board's command page say the `inbox:` row is drawn in the facilitator's view and the `inbox` object is in the JSON form; the bare board draws no such row. (iss-2611040555404486)
- The v0.12.0 upgrade guide labels its run-log path and run-state schema version as v0.12.0's, giving the current `~/.abcd.noindex` path and pointing at the v0.13.0 guide's folder rename. (iss-2610251558011105)
- The artefacts explanation says when an intent is filed as shipped: the build loop audits before its spec closes and holds the close on an unmet or undecided criterion, while a spec closed by hand is audited after, leaving the intent shipped and flagged until the fix is checked again. (iss-2610251558404922)
- The library page, the memory and provenance-substrate chapters, the launch chapter and the tradeoffs entry now say no lifeboat licence gate is built yet, because disembark packs no memory; a kept original stays in the checkout, launch never publishes `.abcd/**`, and a commit still publishes it wherever `.abcd/` is committed. (iss-2610241549275970, iss-2612011606520170)
- The spec glossary entry describes one file per spec in a status folder, broken into ordered steps under `## Steps` (a spec with none being one step), with acceptance criteria left to the intent, and no longer speaks of a directory of numbered tasks. (iss-2610252215032235, iss-2610262033556324)
- The brief's context page points its lifeboat box at the tree the disembark chapter draws, and the press release says the pack reads settled records in one deterministic pass. (iss-2610252215152058)
- The provenance-substrate chapter names `memory.detectLicence` as the licence detector and `package.json` as the only manifest read, and calls the source-hash registry only partially regenerable throughout. (iss-2610252215415128, iss-2610252215429343)
- The build sequence says `ahoy install` asks its questions at a terminal and takes flags or an answers file off one, and which terminal-only questions keep the install partial. (iss-2610262032465065)
- The voyage glossary's example no longer says the voyage log records the host oracle; it names the root SHA and manifest hash a pack's line carries. (iss-2610262032470373)
- The record glossary entry lists every filed id kind: itd, spc, adr, iss, dcn, adm, srp, rfm and rdg. (iss-2610262033548897)
- The land chapter's enqueue step states the stacked-branch deferral and its two ways past: run land again once the other pull request merges, or rebase onto the default branch without the shared commits and run it again. (iss-2611060809182848)
- The reflect chapter names both sources of a seed's unshipped targeted intents: planned intents whose `target_release` names the release, and still-planned intents named in the release's target-move note. (iss-2611060809220159)
- The session chapter lists exit 130, Ctrl-C at the live brief session question at a terminal, which stops it with nothing recorded. (iss-2611060809268698)

## [0.17.1] - 2026-11-24

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

### Added

- **A person sets how many models review each change, and which, in model classes.** Each of the build loop's two code-review roles runs a review set: `review.reviewers` lists one or two classes for both roles or per role, and `review.judge` names one class, `top` unless set, resolved from the repository, machine and bundled layers once as a run starts and kept for the run; a repository's list is clamped to the machine's `review.max_reviewers` (two when unset) with one line naming both files, and an unknown class, or a judge a configuration file names before any judge clears its calibration gate, is refused at the review stage with nothing written (the bundled judge waits). Two reviewers of one role get their own round paths on the same head, any failing reviewer fails the round, and a runner is handed each reviewer's model per request, refused before it starts when the provider allowlist does not admit it. Each round records, per reviewer, its class, the model asked for and the model reported, its verdict and each located `file:line` finding with whether the fix round applied or rejected it, and `implement record --json` marks a finding two reviewers cite at the same file and line as cited by both. When two reviewers disagree, a calibrated judge may only strike a finding it rules false and never passes a round; each struck location keeps its reason on the round's judge, so a finished run's record shows every strike's reason in its JSON and its text. (itd-2610240922461281, iss-2611182238519860)
- **`abcd implement heartbeat` does an unattended run's periodic checks in one command.** It renews the run's reservations, reports each tracked pull request and the free disk against the load gate's floor, and prints one line when nothing changed. (iss-2611220942554289)
- `abcd reserve --renew <id>` renews your own reservation with the footprint it already records, from any worktree of the checkout. While heartbeats run, each renews, half through its lease, a reservation of yours held from a worktree of this checkout whose branch has a pull request open, armed or queued and whose latest reservation commit that worktree pushed; a reservation with no such pull request is reported, not renewed, and lapses on its lease. (iss-2611220942285216)
- `abcd land --state` reports each pull request as merged with its time, queued with its merge-queue entry's state and position, armed, open, or removed from the merge queue with the timeline's reason, so a queued pull request no longer reads as dropped. (iss-2611220942419392)
- `abcd land --review-brief` prints the return a reviewer writes for a head (a delta's with `--rests-on`), built from the labels and verdict words `--record-review` reads a return by, ready to paste into the reviewer's prompt. (iss-2611220942565038)
- **`abcd launch reland` recommits a bot's dependency pull request as the person's own commit, on a local branch ready for `abcd land`.** It checks the pull request against the re-authoring bound the repository's configuration declares and writes the change, inside that bound, to the local branch `reland/pr-<number>`, pushing and opening nothing, and says to switch to that branch and run `abcd land`; the re-authoring workflow's refusal names the command, and the bare listing and the board show the bumps waiting on it. (iss-2611220952509874)
- `abcd embargo fixed` records an embargoed record's fix commits in the embargo store; bare `abcd embargo` then lists each record whose fix a published release holds as ready to publish, naming the release, and writes nothing, and `abcd embargo queue` queues the person's publish step for each, once, while they are away. Publishing stays the person's act, and `launch ship` does not list these records. (iss-2611220942278236)
- `abcd embargo close` takes an embargoed record triaged public-track: triage drafts its closing text from the reason, a verdict recorded earlier has its text drafted at close from the stored reason, and the same embargo scan, digest approval and read-back apply; a record not yet triaged, or triaged as one abcd must fix, is still refused. (iss-2611231340312545)
- **A rule tells a session to set the away mode when you say you are leaving.** A bundled rules domain, `LEAVING`, recalls on the phrases a person uses to say they are leaving (I'm away, I'll be back at a time, I'm leaving now, don't wait for me, carry on without me), and its one rule has the session set the away mode only on the person's own words, never on an idiom such as right away, with the end they gave or, with none, the longest window the mode allows (seven days at most), say so, and say its terms back. (iss-2611211733065807)
- While `facilitator.mode` is `auto`, read as the status line reads it (the default branch's committed copy and the machine layer, never the working tree), every prompt in a managed checkout carries one line beside the away block: a technical question is decided and recorded with `abcd decide` and not asked, finished work does not wait for a person to read it, and an act a command page reserves to the person still waits for them and holds back nothing else. The question gate is unchanged. (iss-2611211700231699)
- While an away record holds, bare `abcd mode` prints a second line with the away end time and the queued count, and bare `abcd mode queue` lists the queued steps one per line and writes nothing, so a run can read what it has queued without ending the away mode. (iss-2611220942578412)
- The load gate runs the paced build-cache trim once before it refuses a test stage at the disk floor, when at least five minutes of its timeout are left, and refuses only if the volume is still low, saying on stderr what the trim freed or why it did not run. The trim is chosen per toolchain from the checkout's version files, and Go's build cache is the one toolchain it covers. (iss-2611220942266387)
- A release reservation's holder is no longer refused every act once other accounts' commits fill the first 64 read above its newest push: the chain read goes on in pages of 64 to 512 commits, and past that limit the refusal names the manual re-arm step. (iss-2611211630529238)
- The guard's agent-launch check for opencode reads more of the line before it: its export walk takes commands in the order they run, so an export inside an `eval` holds for the commands after it; it counts `allexport` assignments in every spelling and `local -x` as exports; it carries a sourced file's exports, and an `allexport` it turns on, into the rest of the line; and the opencode config entry names `OPENCODE_CONFIG_DIR`. (iss-2611211631009033, iss-2611211631105250, iss-2611211631180894, iss-2611211631207098)
- A guard entry refuses `claude`'s settings flag when it sets the bypass permission mode or any allow rule, read from the JSON on the line or a readable named file, as the permission-mode flag already is. (iss-2611211631207208)
- On the check and hook path, the guard reads the code a zsh glob qualifier runs (`e` and `+function` qualifiers) the way it reads an `eval` string. (iss-2611211631294889)
- The guard reads a process listing that reaches the stop command through any filter, `sed`, `perl` or `cut` as well as `grep` or `awk`, as a name search unless it lists only named pids. (iss-2611211631298699)
- The guard hook's first git calls (finding the checkout's top level for the session directory and the call's workdir, and the question route's lookup) run under a 5-second budget, and when git has not answered the hook says on stderr that it could not judge the call and why. (iss-2611211631301882)
- The guard warns on every `git stash` that changes the stash list in a repository with linked worktrees, where every worktree shares one list, and the SHELL rules teach it. (iss-2611220942432452)
- A repository's identity block takes optional Name, Descriptor, Purpose and Listing fields beside the title, tagline and pitch; surfaces template them, and the site leads its hero and page title with the name and descriptor and checks the purpose. A block without them reads as before. (iss-2610311024153333)
- `abcd ahoy install`'s setup plan screen quotes the plan in one sentence of counts that fits 24 rows at 80 columns, and answering `?` lists every change, default and following question in full, which the answers door also writes on stderr for a host to show. (iss-2611152326582649)
- `abcd explain` gives the allowed values of a list-valued flag whose members come from a closed set (`ahoy install --readme-parts` and `--install-tool`, and the tier segment of `--route`), printing `each one of` or `each value's tier one of`; the command facts carry the set as `Each` and move to format version 2. (iss-2611162111195582)

### Fixed

- `abcd build` of an intent reserves only the packages of the spec step it opens next, not every step's, and widens the reservation to each later step's packages as that step's lane opens, backing off with the run kept while a peer holds one; the Footprint line stands where the steps cannot say, so a peer's hold on a package only a later step touches no longer refuses the start. (iss-2611201418535169, iss-2611181755106054)
- `abcd build next` passes over an intent whose start would reserve a path another copy holds as last fetched, and starts the next ready one; a start refused anyway names the intent picked, and a reservation from this copy under an older holder id now counts as another's hold in build next, the board head, the drain's pass-over and the widening, as it does at the reservation. (iss-2611182334466021, iss-2611190011141331)
- `abcd build <iss-N>` fetches origin and judges the issue from origin's default branch, reserving it with that record's `found_at` and saying how many commits this checkout is behind when its ledger disagrees, and a drain lane leaving its landing for a fresh round reads the `found_at` from origin as last fetched, so a checkout behind origin no longer refuses an issue origin holds; where origin cannot be read, the build judges from the checkout and says why. (iss-2611101316317556, iss-2611010953085251)
- A `found_at` naming a lone extensionless file at the checkout's root, such as `Makefile`, now counts as a path when that file is there, so capture, the drain and `abcd build` reserve such an issue rather than refusing or handing it back. (iss-2611190625535337, iss-2611101316419989)
- `abcd implement step --discard` ends a lane at work whose run nothing drives and a lane handed back for any reason, saving the lane's own commits to a bundle in the run's directory first and releasing the run's reservation once no lane is left at work or held; a live run, or an open or merged pull request, is still refused. (iss-2611231404319245)
- An acceptance given with `abcd implement step --discard`, `--release` or `--restart` is written in the move's own write, so a refused move leaves the run's state and fingerprint byte for byte as they were. (iss-2611231404326060)
- A preflight queued at the race gate no longer fails at the two-hour timeout while it waits its turn: the timeout counts only time the race queue is stalled, up to six times the timeout in all. (iss-2611232155470105)
- `abcd ahoy worktree prune` and the sweep reclaim a merged, clean worktree that holds abcd's generated-set reservation cache: the notes archive leaves that file out by its path and opening bytes, and text a person writes at that path is still archived. (iss-2611181412255215, iss-2611221058212814)
- The guard's agent-launch export check follows `SHELLOPTS` exported before a shell, carries the environment and `allexport` into a script the line runs, reads a `set` whose option words the line does not fix as turning `allexport` on, and reads an assignment whose name or value the line does not fix as setting the variable. (iss-2611212039216889)
- The installer's tree check and the secret scanner's binary admission hold each link step of a program's path to the working tree at its real location, so a PATH directory that links into a repository no longer passes them a program the repository chose under a trusted name. (iss-2611202034242491)
- A refusal no longer quotes text a repository file chose: an out-of-set `production_mode` in a repository file is refused naming the file and the accepted values without the value, a legacy identity pin's unknown members are named only as plain identifiers of at most 40 characters, at most three with the rest counted, and capture's restamp refusal names the origin vocabulary without the record's value. (iss-2611170005148886, iss-2611170055409898)
- `abcd ahoy install`'s notes and refusals say why a step failed in words, with the git command that shows git's reason where git refused, and no longer carry git's message or a path outside the working tree. (iss-2610152204588951, iss-2611162118486104)
- The stop check no longer hands a session, as work it owes, a branch checked out in another store worktree that no record ties to a session while another live session works in the repository: a note names the branch and says to leave it unless this session made it, and `abcd ahoy worktree add` records the branch it makes or checks out with the session that ran it. (iss-2611211734561033)
- While an away record has ended unclosed with a queued step or a recorded stop unread, every prompt gives the session one line too (the window ended, the away checks no longer hold, and the mode is set again only on the person's word), and the person's line says sessions ask and stop again. (iss-2611211733085834)
- A planning interview no longer stops before its first question when a peer commits in another worktree: its tripwire reads, of the refs every worktree shares, only the branch its own checkout's HEAD names, and its own branch moving still stops it, naming the branch and its old and new commit. (iss-2611012144422634)
- A delta review (`--rests-on`) passes over a clean merge of origin's default branch into a reviewed branch when the merge has one merge base and its incoming side touches no file the branch's own commits change; the record path and the merge gate judge it the same way. (iss-2611220942424500)
- `abcd reading` and `abcd scribe` park and read back a bundle or context under one shared 64 MiB limit, and assembly refuses one past its reader's limit naming the size and the limit, so a large repository's reading or scribe context no longer fails at ingest on a bare size-cap message; the scribe chapter's disclosed limits state it. (iss-2611040555379758, iss-2611040555430199)
- `abcd reading assemble` no longer reads an opening `<h1>` inside a code span as a raw-HTML heading running to the end of the file, and its refusal quotes a heading's title by its opening words. (iss-2611040555367558)
- `abcd guard question`'s outcome line says a checked draft's only findings are structural, or how many refuse, instead of saying it has none, so it agrees with the findings line below it. (iss-2611011943547454)
- `abcd inbox` reads whole only the newest 200 waiting reports and ends the listing with a line counting the rest, and `show` and `promote` read only the report they look for. (iss-2611150658164454)
- `abcd identity` checks the marketplace catalogue's plugin description as an identity surface, rendered from the block's listing line as the plugin manifest's is. (iss-2610241606415232)
- The comparative cold-reading definition asks for a criterion's declared name alone, the text before the dash, so a comparative run's items match the declared criteria at ingest. (iss-2609022226104492)
- The lint chapter of the design brief states the tree gates' real exits: record-lint and `abcd lint docs` exit 1 on any blocker, 2 when the lint could not run and 0 otherwise, warnings included; the 2/1/0 tri-state belongs to bare `abcd lint`. (iss-2610241550303964)
- The README says the facilitator board shows the intents being built or ready to build, each with its spec, then a count of the rest, and that a shipped intent's criterion judged not met files a major issue the next release cut does not pass while it stays open; the terminology crosswalk's Memory row covers memory notes and the library's cited pages. (iss-2610252211549081, iss-2610252211559933, iss-2610251558471369)
- The design brief's naming table says a `*<DOMAIN>` command may start the prompt or follow whitespace, the site chapter names the project-site files written beside a composed site, the press release names the host-delegated oracle by its glossary term, and the library glossary entry names the sources corpus as the store beneath the library. (iss-2611040554024081, iss-2611040554507299, iss-2610262031246229, iss-2610262038322994)

## [0.17.0] - 2026-11-17

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

### Added

- **Breaking: the model classes are renamed for their use, and the person sets the whole model set.** The four classes are now `research`, `top`, `default` and `small` (`top` is now `research`, `middle` is `top`, `below` is `default`, `smallest` is `small`), and the machine's own configuration says which model each class holds (`models.classes`) and how hard each works (`models.effort`, one level or one per class, `high` unless set); a repository still names which classes review and never which model a class holds, and its `models.*` values are skipped with a line naming the machine's file. A configuration that names `middle`, `below` or `smallest`, or a machine class map that sets `top` without `research`, is refused naming the key, the file and the new names, so each such file is rewritten in the new names; a review list naming only `top` still resolves, with a line saying which model `top` now stands for and that the strongest class is `research`, while a judge a configuration file sets is refused until a judge agent clears its calibration gate. With nothing configured each review role runs two reviewers, at `research` and at `default`, with `top` named as the judge, which stays waiting until a judge agent clears its calibration gate; this pair asks the strongest class on every review round, so it costs more and reaches a subscription's limit sooner. A run state written by this release is refused by an earlier abcd, and an older one is migrated with each reviewer keeping its model. Every surface that shows a class shows its model and its effort beside it. (itd-2611101419006280)
- **Breaking: a review's verdict names the head it judges in full.** `abcd land --record-review` and the build loop read every return by one rule: under the `### Verdict` heading, the first line opens with the verdict word and names the full head (a plan review its draft's full digest), or a `Head:` line directly under the heading names it. The first full name after the verdict word is what the verdict judges, the rest of that line is not read as a name, and a record id's digits are read as that id. A return of the older shape, a qualifier on the verdict included, is refused with instructions for writing it again, and a verdict with no `### Verdict` heading above it is refused naming the heading. A receipt recorded before this rule counts neither at the merge gate nor as a delta review's base, so each such pair is recorded again, and a judge whose launch reports it stopped short does not count. `abcd land --help`, the reviewers' pages and the loop's review brief state the shape with an example. (iss-2611060104145956, iss-2610311339293870, iss-2611040712384537, iss-2611101222229613, iss-2611141504118241)
- **`abcd sweep` lists what a repository has left lying around, and clears only what is provably finished.** Bare, it changes nothing but its fetch from origin and lists every worktree, local branch, reservation and waiting inbox report with what `--apply` would do or why it would leave it. With `--apply` it removes the worktrees and branches whose work has merged and whose trees are clean, deletes spent branches on origin, dispatches the reservation-sweep workflow for spent reservations, and, in abcd's own checkout, files the waiting inbox reports into the ledger. A worktree in use by a live session or locked by another tool, the embargo store, and anything dirty or unmerged stay, each named with its reason; a worktree a dead session left with uncommitted work is kept, its diff and untracked files saved as a patch in the notes archive. It judges against the default branch freshly fetched from origin, never forces a removal or stops a process, and `--json` gives the rows. (itd-2610222214476887, iss-2610222001116066)
- **In a repository abcd manages, the provably spent part of a sweep runs on its own.** After a landing sees its pull request merged, when a build start or resume closes a merged lane, when a drain finishes a merged lane or ends, and at a terminal drive's end unless it was killed, halted or stopped, abcd removes the spent worktrees and deletes only the branches it made under a lane's exact name, keeping every other branch for an applied sweep. It is bounded at two minutes and stops between removals, and a spent store worktree holding any ignored file outside its local tier, or whose listing fails, is kept and listed for an applied sweep. `sweep.automatic: false` turns it off. (iss-2611150649557869, iss-2611161722120909)
- **`abcd drain --drive` takes new releases itself at a lane boundary.** When a newer stable release is published, the drive fetches it into a private staging file through the verification `abcd update` uses, runs it read-only against the drain, proves it with the drive's full live check, and only then swaps the installed binary and carries on from the drain's own state with the same cap, bound, skips and profile, saying in one line which version it moved from and to. A release that fails any of those steps changes nothing: one the checks or the live launch refuse is reported once and not taken again in this run, a failed read-only run is reported once per reason and tried again at later checks, and a network fault, rate limit or timeout while fetching it, or a limit or outage met during the live launch, is no verdict on it and is tried again at the next check with one line each time; a swapped-in binary that cannot start the drive gives way to the kept copy. Only a binary installed from a published release updates this way, never a source build; the consent screen says so in one line, and `--no-self-update` turns it off. (itd-2611062149308723)
- **A session that takes over unattended runs steps on from what abcd wrote down.** A run records its live driver (session, process and start time) and each runner launch with its route, and refuses a second driver while the first is alive. `abcd implement resume` lists every run this machine drives with each lane's stage, each agent alive or lost by its own process, the receipts that arrived uncollected, the pull requests waiting, how far each lane's base has moved and each lane's uncommitted files, and a waiting receipt is collected before any fresh agent starts. A stop or a take-over saves a lane's uncommitted work aside before a fresh agent starts and records where it went and how many files; `abcd implement status` does not show the driver, the launches or the saved work. (itd-2611041549461012, iss-2611022247128872, iss-2611032348373007)
- **abcd's questions are checked before the person sees them.** abcd's question-writing agent checks every draft with `abcd guard question`, fixes every fault and checks again, and returns only a question that passes; a question too long for one screen is split into numbered parts (Q1a, Q1b), and one with too many answers offers the first of them and a None of these answer that leads to the rest. A question's header is its number alone, and the agent running an interview asks only what the writer returns. A question the hook refuses gets every fault named, grouped by rule across every tab, with abcd's check named as the way to get it right. The writer was proven in labs; its run in a live host session has not yet been seen. (itd-2610230756259215, iss-2610230745597968, iss-2610301855200679)
- **A repository sets the layout limits of abcd's questions.** `.abcd/config.json` sets `question.rows` (24 to 60), `question.label_words` (4 to 8) and `question.description_sentences` (2 to 4), and the person's own configuration may set each lower, never higher; the rows default is 32, so a team on 24-row screens sets `question.rows` to 24. A value outside its bounds is refused naming the key, the value, the bounds and the file, and the hook then refuses every abcd question until the file is fixed. `abcd guard question` checks a drafted question read-only with the hook's own decision, reporting every finding, each tab's rows and the limits in force with the file that set each, and exits 0 with no finding, 1 on a finding and 2 on an unreadable draft, a refused limit or a store it could not read. The rules that protect the person stay fixed in every repository. The limits and `abcd guard question` reached v0.16.1 with no line of their own. (itd-2610301914350541, iss-2611040555499163)
- **Agents are corrected when wrong and steered where no check reaches.** The prompt hook's whole output (rules, notes, status and the away block together) stays under the host's 10,000-character cap: a domain that does not fit goes as its first rule and a line giving the command that shows the rest, a note too long to fit comes back as one line, and only what was sent is recorded as sent. With the guard on, a prompt about shell work gets one line saying a guard judges each command and the rules for the commands it only warns about; what it refuses reaches the agent at the refusal, saying why and what to do instead, in a sub-agent as in the main session. With the guard off, every shell rule is sent as a steering rule opening `Hazard (guard off)`. `abcd rules SHELL` still lists every hazard, and `abcd rules --json` separates the steering rules from those a check carries, with their sizes. (itd-2611041636196213, iss-2611041419354106)
- **`abcd explain` tells an agent how to call a command, from the abcd it runs.** `abcd explain <verb> [<sub-verb>]` prints the command's one sentence, its flags with their types and allowed values, the input it accepts with that input's schema version, and one example, in at most 40 lines; for a command that reads a `--*-json` input it gives that input's shape and an example the command's own decoder and validator accept. The per-command JSON files, each command page's generated block and `explain` are made from one source of command facts and checked at every build, a lint names a page whose prose names a flag, command path or schema version the facts do not hold, and each command page opens by telling the agent to ask `abcd explain` before it fills in an input. (itd-2610301346085246, iss-2611161802565435)
- **abcd records how each change landed.** A lane's records commit carries `Admitted-by: drain <rule record>` or `Admitted-by: build <spec or issue id>`, and is made even when the lane changes no record; an issue-keyed build's commit carries its resolution, the `Admitted-by:` line and the disclosure, in that order, and its pull request's body carries the same line. A run's state names the rule that admitted it, and a branch a person lands through `abcd land` gets no added commit or trailer. `abcd landings` lists the commits on the default branch's first-parent line, newest first, each with its pull request, its class (`person-approved`, `drain`, `automatic` or `person-push`), the rule that admitted it, the lane kind, the approval it saw, and the issues and intents its `Resolves:` and `Delivers:` trailers name. (itd-2610301850454860, iss-2611121820113703)
- **Session and agent worktrees live in one machine-scoped store that abcd lists and reclaims.** `abcd ahoy worktree add <name>` makes a worktree under abcd's home, keyed on the repository's root commit, and writes nothing beside the checkout. Bare, `abcd ahoy worktree` lists the store's worktrees for this repository with name, branch, path, whether the tree is clean and whether its branch has merged, and names any worktree of the repository outside the store; `abcd ahoy worktree list --all` walks every lane on the machine. `abcd ahoy worktree prune` reclaims a merged, clean worktree, moving its private notes into a dated archive and naming each removal, and points out a worktree gone quiet without merging, which goes only when named. The `/abcd` status board says how many worktrees the store holds for the repository and how many are reclaimable. (itd-2609091014076309)
- **Sessions on any account, machine or cloud host announce what they are doing, and a person reads everyone's status with one command.** `abcd announce` posts a fixed-form announcement (a kind, an item, the sender, the working copy, the time and an expiry) as a commit that changes no file on the sender's own status branch, retried up to three times on a lost race and never force-pushed; free text, a record not yet public and an embargoed record are refused. Other sessions are shown each announcement once, rendered from its fields alone with the line that it grants nothing, the sender marked verified, claimed or doubtful against the forge's record of who pushed it, and the prompt never waits on the network for it. `abcd status` fetches once and lists the announcements newest first, with who holds which reservation and any release being cut, and a failed fetch is said rather than shown as an empty list. A release cut holds every merge with a reservation: while it holds, `abcd land` in any copy but the one cutting pushes nothing and exits 3, and build and drain lanes wait until the cut is done. (itd-2609151838312703)
- **The Go build cache is trimmed to a size limit.** `abcd ahoy worktree prune` and the new `abcd ahoy worktree trim-cache` delete the oldest entries until the rest fit under `load.go_cache_limit_gib` in the person's own configuration, 100 GiB by default and never set by a repository, keeping every entry used in the last 3 hours whatever the limit and saying so when those alone exceed it; a cache under its limit loses nothing to age. The build loop starts `trim-cache` detached when it makes a lane, at most once an hour across the account, and the load gate's refusal offers it. Prune's JSON reports `limit_bytes`, `keep_hours`, `size_bytes`, `left_bytes` and `over_limit` in place of `unused_days`, so a script reading `unused_days` moves to those fields. (iss-2611041338455722)
- **`abcd agents` lists the agents abcd started and adds them up.** From the launch ledger on this computer it prints one line per launch: the session or run that asked for it, the work, the billing route, the model, the tokens, the cost, the API time and how it ended. Bare, it lists this session's launches; `--run <id>`, `--session <id>` and `--all` choose others, in text or `--json`. Money is counted only for launches billed to a named key, a subscription's cost is shown as an estimate, and every cost is the harness's own estimate. It writes nothing, and exits 2 where launches are on record and no session or scope says whose, or where two scopes are given. The verb reached v0.16.2 with no line of its own. (iss-2611060810148228)
- `abcd drain --drive --profile <name>` chooses one of several profile directories by name, each under every check the single directory takes, so a person with two subscriptions keeps both as profiles; a run keeps the profile it started on. (iss-2611061000134366)
- Every minting verb cuts a record slug at `records.slug_cap` in `.abcd/config.json`, 40 by default and 16 to 200; a record-lint rule holds committed names to it, and the commit-msg hook refuses a hand rename over it before the commit exists. (iss-2611052241331003)
- record-lint's `intent_layout` rule, at warn, names on its line each layout statement that would make a draft or planned intent read not ready (a fence or HTML comment that never closes, or fences or comments whose extent turns on the layout around them, a fence indented four columns under a list item among them), with the remedy the build's readiness check names. (iss-2611121000338677)
- **A drive holds more of the checkout's git setup steady across its lanes.** It holds the hooks tree at every depth, read from the hooks directory git takes at the checkout from every scope, with `info/attributes` and every watched setting at every scope; a lane's pin proves its hooks at every depth and refuses a symlink that leaves the directory, and the drive's start proves an in-tree hooks copy against origin's tip. Beside the settings its fingerprint watches, it holds each setting a git command of the drive can read that names a program, and the `http.*`, `push.*`, `remote.<name>.*`, `fetch.*`, `transfer.*`, `url.*` and `promisor.*` settings and `extensions.partialClone` that change where a networked git goes, whom it trusts or a value it sends, read at each lane worktree's own scope too. In a drive its pushes pass `--no-follow-tags`, its fetches go into no submodule, a sync's merge is not made over a checked-out submodule, a read-only merge keeps `merge.renormalize` off, and a log or show that can show a signature check asks the drive's check. The implement page states what one account cannot hold. (iss-2611131308266006, iss-2611141812055152)
- A drive's isolated git judges a subcommand on its starts-nothing list by its form and a listing by its exact words, the comparison's own reads never ask the drive's check, a git that did not run counts as a failed read before any exit status, and the spot-check store's git keeps the lazy-fetch floor and says when its push did not run. A failed read of `core.hooksPath` lands on the safe side in ahoy's commit-message check and in the approver's write check for a drive stage; the ahoy banlist report is not covered by this change. (iss-2611140432160343)

### Fixed

- A drive no longer idles on an implementer receipt refused for the work it reports. While the file holds the bytes judged and no runner has claimed the role since, the drive sets the receipt aside under the lane's aside directory, with the report and the definition of done's output, records the refusal and the digest, and starts the role again; each consumed receipt counts as a refused step, so the third in a row hands the lane back as stuck at the drain's stuck bound, across a fresh drive on the same state too, and a stuck lane goes back to the next drain move rather than waiting on the outage clock. (iss-2611071242184002)
- A drive lets a lane's issue go for a limit that lasts, a reset an hour or more off at once and any limit once it has held an hour: it saves the lane's work with the stop's own save, reserves again through the usual path with the footprint it held, and drops the lane holding nothing when the issue has finished on the default branch or a peer holds it. (iss-2611052230565049)
- The loop widens a lane's hold to every path its branch changes beyond the reservation, for an intent's run as for an issue's: when it reads a stage's receipt, before each validator step, and at the fence before the push and the arming, in one reserve that keeps every path already held, reserving decision records and the records the landing changes by their own names. The loop holds the credential, so a walled stage is no longer told to run the widen command; a path another copy holds is a wait bounded by the lane's minutes limit, naming the path and the holder. `abcd implement widen` takes an intent's run, and a resume over this copy's hold keeps the paths it names. A drive already running on an older build keeps the old behaviour until it is restarted. (iss-2611101316537446, iss-2611110638266241)
- A lane's hooks are pinned as it opens, from the commit it opens on, which origin reports as its default branch's tip, once its hooks on disk are proved to be that commit's, so a reviewed hook change merged on the default branch during a drive no longer stops the later lanes; a hook changed inside a lane is still refused. (iss-2611071820538335)
- A lane's definition of done fits inside the harness's command limit of about ten minutes: AGENTS.md states the shorter check a lane runs, the drive runs `make preflight` itself before landing, and the CLI tests no longer read a stage's launch names from the environment. (iss-2611071938134508)
- Inside a walled stage the scanner reads the machine's home, not the stage's own folder, as the person's, so a lane's definition of done no longer fails on a rewritten `$HOME`. (iss-2611070746225532)
- A walled profile can start logged in: a drive's start moves the harness's synced copy of the account's skills out of the profile into a folder of its own under abcd's home, closes the profile's skills folder so the copy is not synced back, and says where it went; a skill a person placed there is still refused. This has not yet been seen on a live start. (iss-2611070737080661)
- A machine whose agents run only on the subscription harness can run a drive's reviewers: the walled launch admits the harness vendor's own models with no provider block, every other model keeping the provider allowlist, and a drive refuses at its start a review set no route can launch. (iss-2611080057001367)
- A drive's live proof passes on a harness whose start-up report lists no server tools: it reads the approver from the status of its one server, admits only the harness's own plugins and runs in a repository whose commit is the approver's base, and a wall's refusal names the harness's version. A run stays on the harness file it proved, a stage does not update the harness, a stage's commits carry no harness attribution, and a stage's command lines and file tools stay out of the profile's directory and start no program the line itself makes. (iss-2611061913041202)
- A drive's start says which settings it reads once, the machine's runner and provider settings, and that the class map and the review set are read again as each run starts; the drain command page and its brief page say the same. (iss-2611110527425474)
- The help for `abcd drain --max` says a terminal drive caps at eight lanes when no cap is named, as the code does, so a person planning a long run knows to raise it. (iss-2611052230577572)
- A run's whole state is saved through one writer: a file that states another schema version is replaced only by the live session the run's control record names as its driver, and any other session's save is refused with nothing written, naming the file, both versions, why and the way on. A step, a take-over, a resumed build and a drain claim a run whose driver is gone or that names none, so an upgraded driver and a new drain save at this version, while a run another live session drives is left to it. A drive that meets a lane whose run it may not save passes over that lane and goes on with its others, and a drive left with only such lanes ends naming them, leaving the drain open for a later drive. (iss-2611110933196955, iss-2611120957377169)
- A drive takes a run whose recorded driver is the process its own terminal runs under, as after `abcd implement resume --take`, when that driver names no session and nothing but shells runs beside the drive; otherwise it waits, and says what kept it. (iss-2611140902531015)
- `abcd build` refuses a spec whose own text says it is not ready: an open item under its Open Questions, a sentence opening Not READY, a bold Open label, or a fence or HTML comment that never closes or whose extent turns on the layout around it, read as the rendered page shows it. record-lint's `spec_unsettled` rule refuses the layout cases in an open spec, and the readiness check's blocked row reads the open spec's own `blocked_by` beside the intent's. (iss-2611101318042398)
- A build that finds its run live closes each lane whose pull request merged by a merge commit, once origin's freshly fetched default branch holds the lane's pushed head, and goes on in a new lane on a new branch cut from that tip; a branch with commits past the merge resumes as before, a worktree holding files its removal would lose is refused by name, and a squash or rebase merge is not closed this way. (iss-2611101317510356)
- The build's peers check counts a local branch as holding a record only when a worktree has it checked out, naming a branch checked out nowhere in its passing row, and a drain's unreadable-peer refusal skips such a branch too. (iss-2611090125008163)
- The implement loop's branch delete, the guard's delete proof, the peers check and the session branch recorder share one rule for a held branch, which reads a stopped rebase or bisect in every git dir and a rebase's update-refs list and fails closed, so a lane branch a stopped rebase still holds is kept. Their refusals name a linked worktree's checkout path rather than git's admin dir and say when a stopped rebase will rewrite a branch only its update-refs list names, and the preflight secret scan says when its verified secret scanner could not be run, naming the temp dir and the `TMPDIR` to set. (iss-2611090624077505, iss-2611091024463842)
- The run state's version checks share one walk over every stored route, so a file of version 24 or lower carrying `effort_asked` on a receipt's route is refused naming it, and a test drives the real validate stage through the states the earlier test never reached to hold the `--route` prediction to the roles it hands out. (iss-2610230235262742, iss-2610222212301498)
- Two rules each have one home: the implement loop renews a reservation by claim's rule rather than its own copy, and every writer that fences or spans code counts its longest backtick or tilde run through one helper, with tests that fail on a copy. (iss-2610171047088861, iss-2610140739284100)
- `abcd spec close` refuses, before anything moves, an intent whose related issues name one it does not resolve, naming each and the ways out; a closing build lane asks the same, not counting the issues its own receipts resolve. (iss-2611060603312990)
- The doc-fidelity gate accepts a review whose reviewed commit has HEAD's tree and says which review it stood on, so a reverted release roll whose tree is byte-identical needs no review recorded again; a changed tree or an unresolvable commit stays refused. (iss-2611060603332537)
- record-lint reports a cited id naming a record on an open pull request's branch on origin as a pending reference (`prose_citation_pending`) instead of refusing it, and the release cut refuses under `unlanded-reference` while any citation names a record the tree being cut does not hold, and lists each forward-looking marker whose records have reached the tree for removal. (iss-2611031731385043)
- **With the person away, the stop check owes a session only its own work.** It reads the stopping session's id and leaves out what another live session holds, naming each holder once: the lanes of a run another session drives, a live drive's lanes and the reservation only its runs are for while that process runs, a branch another session's guard recorded creating, and a branch checked out in a worktree a live peer started in; each is owed again once its holder ends. A session's own run's lanes and reservation stay owed, a branch stacked on a peer's is still judged, and a copy two live sessions share is named once as a breach of one session per checkout. (iss-2610311406481214, iss-2611020719483054, iss-2611070830056851, iss-2611150851542274)
- With the person away, the stop check owes no base merge for a pull request into the default branch that is behind its base and armed or queued, where the forge's live rules declare a merge queue; one nobody armed reads arm it, and a rules read that fails leaves the item as before, with a note. (iss-2610311339274372)
- The away-mode stop hook's wake deadline is never earlier than three minutes from now, so a wake scheduled at once can always meet it. (iss-2611011332417169)
- With the person away, an owed set whose every capped item has a live full preflight of this account at that item's head, with no receipt naming that head yet, counts as waiting: a qualifying wake releases the stop for up to 18 hours from the first check that found it so, counted afresh when the capped set changes. Only a whole preflight run counts; a lane agent, a race or narrow test run and a host's background agent do not. (iss-2611101316053555)
- With the person away, a local branch whose every change since its merge base, to each path's exact mode and object, is recorded in a commit the default branch contains reads as superseded rather than owed a push, with a note naming it for the person to delete, a branch whose upstream is the default branch itself included; any change no such commit wrote keeps it owed. (iss-2611160240149245)
- The prompt hook's transcript step runs beside the rules, notes, status and away block and redacts a staged transcript in kept parts, starting no part after 110 seconds, so a transcript that outlasted the host's 120-second limit is finished over several prompts instead of timing the hook out at each one; the session-start drain does the same within its own limit, and one stderr line names `abcd history drain` for what was left. A transcript that cannot be split, or a single part whose redaction outlasts the limit, still ends the hook there. (iss-2611101302324425)
- `hooks/session-start.sh` reports a failed bootstrap as a notice on stderr when a plugin binary ran, and exits with the entrypoint's status, so the host shows the entrypoint's notices rather than an empty startup error banner. (iss-2610161125115941)
- Every prompt re-asserts a session's hold on its persona name: a missing entry is made again for the process now running the session, and when another running session holds the name the later one takes the next free name and that prompt says so once. (iss-2611141504101439)
- The prompt hook reads only the announcements it has not yet shown, through an index the intake keeps beside them, rather than every kept announcement; `abcd status` still reads them all. (iss-2610161839527371)
- A reservation view keeps the set of generated files matched against origin's tree in the local tier, keyed on the tree, the matching budgets and the binary, so views pay for the match once per move of the default branch; a kept file that git tracks, is a symbolic link, is past 16 MiB or answers another key is read afresh. (iss-2610170833428011)
- A session's clear of its own title takes the name register's lock and reads the process table only when a live entry accounts for it. (iss-2610152329345301)
- **The guard's approver judges every git setting git documents as naming a program.** Its list holds each setting in git 2.52's git-config and git-archive pages and Git LFS 3.7.1's config page whose job is to name a command, a program path or a helper, to pick the program git starts, or to switch one on, refused as a local config write and as a command's own setting. It also judges a section rename onto such a setting, the command-line options git documents as the form of one, `--exec-path` given a directory, and the environment variables that name a program, set on a git command or earlier on its line; a command line that rebase `-x`, submodule foreach, bisect run and their like hand to git is approved only when spelled out and cleared as a line of its own, and a line holding a loop, a function, an eval or an assigning expansion is read whole before any git command in it is judged. The guard's hook is unchanged. (iss-2611160001261097)
- `abcd ahoy worktree prune` archives every file in a worktree's local-tier `bin/` except the binary `scripts/abcd.sh` builds, so a script kept there is saved with the notes, and a file the archive cannot vouch for keeps the worktree. (iss-2611041759314115)
- The prune's warning for a quiet worktree counts its ignored files the way the removal does, so a file only the default global ignore file matches is named, and prune's reclaim rows name them too. (iss-2611161729040358)
- `abcd ahoy worktree list --all` shows each lane of a repository registered in abcd's history index under its registered name and path label, read from the person's own home even inside a walled stage; an absent or unreadable registry leaves each lane under its root commit, with one note line for an unreadable one. (iss-2611151025411432, iss-2611151551240397)
- When a worktree's checkout hook fails and finishing the worktree then fails too, `abcd ahoy worktree add` names the hook's failure first and the finishing failure after it, and the build loop reports it with the store's remedy. (iss-2610231125096250)
- The load gate keeps an earlier waiter of one account ahead of later waiters of another: its crossed-waiter cap counts only at looks where crossed waiters alone would hold the gate shut at one slot, with no race run live. (iss-2611151649449938)
- abcd builds on Go 1.26.11, which carries a standard-library `net/http` fix; every setup-go step and the pinned-toolchain resolver read the version from `go.mod`, and govulncheck passes on it. (iss-2611110928038046)
- The preflight scan script's cleanup runs to its end when a second hangup, interrupt or termination arrives during it, so no scan copy is left in `TMPDIR`. (iss-2611111850449220)
- The spec and intent page readers and the docs lint pair inline code spans as a rendered page does: the lines below a backtick left open, to the next blank line, are read whole rather than blanked as code, a backtick behind an odd run of backslashes opens no span, and the crosswalk rule pairs each table row alone. (iss-2611121843363011, iss-2611130850006749)
- The README contents part lists a heading as it renders: a heading's backslash escapes stay as written, and an escaped tag, link or bracket stays text rather than being stripped as markup or cutting a link short. (iss-2610112021163993, iss-2611161558121669)
- abcd's own checks hold tighter: the release-gate detector test runs the committed detector and fails when a checker prompt is left unfilled; pseudo-terminal tests retry a machine briefly out of pseudo-terminals and then skip with the reason; the load-domain test's burner no longer depends on the system's `sleep`; test reuse reruns every check of a test that starts a program under a name that is not a string literal; and the note-line audit follows layer notes whatever its variable is called. (iss-2610151050390126, iss-2610151050413162, iss-2611141634129814, iss-2611051719413677, iss-2611121942072836)
- Command pages say what the binary does: `ahoy` names the git API lookup among the provenance failures that write no entry and names `history.lineage` among the ids an answers file may answer; `peers` says `fetched_at` is absent and `age_seconds` is null when nothing has fetched; `launch` states its version-order rule with no release number to age; and `intent` documents `interview.redrafts` (0 to 10, 3 by default, in the repository's `.abcd/config.json`). (iss-2610141706064461, iss-2610151422166945, iss-2610151422179394, iss-2610241550154898, iss-2611040555506702)
- The user docs are corrected: the install guide names the bootstrap attempt made after a question is answered; the v0.14.0 upgrade guide names v0.14.2 and says `/abcd:memory` is an agents' command the host refuses to a person; the how-to index names every section of the v0.13.0 guide; and the rationale page counts three roles, as the roles page does. (iss-2610251557469666, iss-2610251558166678, iss-2610251558250996, iss-2610251558360735)
- The design record matches the binary: the guard chapter says an old abcd home folder left in place blocks every guarded call until it is renamed; the intent and launch chapters say that with no routing table only the stderr fallback line is absent; the lab chapter gives its exit 1 artefact clause to the preflight and the sweep alone; the site chapter covers a site already live; the librarian term is marked a design target; the reserve chapter lists a release reserved during another's cut among its exit 3 cases; the root records index lists every optional config record; and the surfaces register keeps one row per entry in name order. (iss-2610230851446558, iss-2611040554283063, iss-2611040554308925, iss-2611040554354084, iss-2611040554512469, iss-2611040555153652, iss-2611040555429917, iss-2610241549107888, iss-2610151050395768)

## [0.16.2] - 2026-11-06

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

Targeted and not shipped in this release, so each targets the next release (`next`): itd-2611041549461012 (targeted `next`).

### Added

- **One command stops the unattended runs of each account that chose a shared folder.** `abcd implement stop`, typed from the person's own account, takes hold at each run's next move through `abcd implement step`, `abcd build`, `abcd drain` and `abcd drain --drive`: the run opens no lane, hands out no stage and starts no agent; an agent in a call finishes that call and its receipt is collected; then each lane's uncommitted work is saved aside, the run's reservation is released and, where a shared folder was chosen, the day's page is written to the account's directory in it. It stays until `abcd implement stop --lift`, except that on Linux, where setup suggests a temporary tree for the shared folder, an age cleaner may remove a stop that has stood for weeks, and a run it has not halted then goes on; a run it halted stays halted until `abcd implement resume --take <run-id>` reserves the work again; bare, `abcd implement resume` lists the unfinished runs this account can read, which is where a `<run-id>` comes from; a run on another account shows from that account. Each account that takes part chooses the folder with `abcd ahoy shared-folder`, naming the account it takes a stop from; every account on the machine can read that folder, so it is meant for a machine no other person shares, and with none chosen a stop reaches only that account's runs. Setting a stop, lifting it and choosing the folder are the person's own acts: the guard's rule refuses them to an agent and the command refuses a caller with no terminal or under a host session, which holds against an agent acting by mistake and binds one only where an operating-system account separates them. Where the command cannot tell whether a host session is above it, a stop is still set, and only a lift or a choice of folder is refused. A pull request armed before the stop can still merge under it, since nothing disarms it on its own: where a halted run's lane recorded it armed, `abcd implement resume` names it with the command that disarms it, and so does the day's page where there is one. Tests stand in the second account, and no run between two real accounts is on record. (itd-2611041549471712)
- In `abcd drain --drive` the first interrupt, hang-up or termination is a stop for that run: the agent in a call finishes it, the lane's uncommitted work is saved aside, its reservation is released and the last lines name the run, the lane and the command that takes it up. A second signal kills the running agent's process group and exits at once. `abcd implement stop` ends a drive's wait within about a minute, a wait on a limit or an outage included. Tests with stand-in agents cover this behaviour; it has not yet been seen on a real run. (itd-2611041549471712)
- **`abcd drain --drive` makes a drain's moves from a plain terminal, and `--until <date>` sets one time bound on them.** The drive starts each agent itself, on a separate login and this account's subscription. Before its first move it shows the cap, an estimate of the agent runs, the runner and the route, and asks once; `--yes` is the scripted answer. Its run on the real harness is still owed and the key route is not built, so its tests cover it with stand-in agents. `--until` takes a date, read as the end of that day on the machine's clock, or an RFC 3339 instant. Under the bound the drive waits for a rate limit's reset however far off, probes a limit with no reset on a capped backoff, and waits through outages and stuck queues at a capped interval. At the bound the run ends with the lane on its branch and its reservation released, and exits 0, or 3 where the run held an issue back. With no flag the default is an eight-hour limit on each wait. The bound is a time, not a limit on what the run spends, and the cap stays eight lanes unless `--max` says otherwise. (iss-2611050753557564)
- **A short test waits at a gate of its own.** `abcd implement load --wait --narrow -- go test` naming at most three packages outright waits on its own limit, `load.narrow_runs` in the person's own configuration, and takes no whole-run slot and no place in the whole-run queue; a whole run counts it through the load figure alone. The load limit and the memory floor still shut it, and a command the gate cannot read as narrow (`make`, a wildcard, `-race`, or one without the mark) stays a whole run. A wait through `abcd implement load --wait` defaults to six hours, and one that gives up exits 1 and ends with a line opening `LOAD GATE TIMED OUT`. (iss-2610260845422800, iss-2610241415121917, iss-2610241920339387)
- **A wording fix can rest on an earlier full review pair.** `abcd land --record-review <return> --record-review <return> --rests-on <base>` records a delta review of what the branch's own commits changed since the head the last full pair passed. Land accepts it, at recording and again at the merge gate, only while the head descends from that base and those commits change plain prose in the paths `/abcd:land` lists, within 30 lines, 3 files and 64 KiB of patch, holding wording alone: no record or file named, no code, and no file added, removed or moved. A delta rests on a full pair directly, never on another delta. Code, open issues, decisions, intents, specs, research, the brief and the ADRs always take a full pair, and a preflight still binds one head. (iss-2611012123291272)
- **`abcd status` and the prompt's STATUS block name a red scheduled run.** A repository names its scheduled workflow's file as `status.scheduled_workflow` in the `.abcd/config.json` on its default branch. Each then names a red latest verdict with its URL and age until a green replaces it, reading back past runs that reached no verdict. A workflow with no verdict for a few of its cycles, and an answer that is missing, stale or unreadable, each say so rather than read like green. The prompt hook refreshes the answer in the background once it is an hour old and the block reads only what is stored, so the prompt spends no time on the network. Where no workflow is named, nothing is asked or shown. (iss-2611050035192370)
- **A session whose setting reads as off a profile is warned.** `abcd mode autonomous`, a `build` or `drain` run while the away mode holds or its record cannot be read, and `abcd implement join --role first` in any mode each print one `WARNING:` line on stderr after the move, naming what abcd cannot check and asking to be passed on to the person. Nothing is refused and no exit code changes. The check reads one setting and proves no wall: a profile is a separate login and settings on one operating-system account, not a boundary. `abcd drain --drive` prints no such line. (iss-2611032327111678)
- `abcd land` keeps an arming to a head the merge gate arms. Where its push will move the head of an armed or queued pull request from this repository, it withdraws the arming first, reads it back and says so, and the enqueue step arms the new head only where the gate allows; where it cannot make the withdrawal it refuses and pushes nothing. In abcd's own repository the committed pre-push hook refuses a fast-forward it reads as moving that head, naming `abcd land` and the command that withdraws the arming. (iss-2611050535437225)
- `abcd ahoy worktree prune`, when it removes at least one worktree, also deletes Go build-cache entries unused for two days and says how many entries and bytes went; `--dry-run` reports the same and deletes nothing. It acts only on the directory `go env GOCACHE` reports, when that is a real directory this account owns with a Go build cache's shape, and only on its entry files, and a skip or a failure never fails the prune. The age is fixed, so a cache whose entries are all recent frees little. (iss-2610290717018523)

### Fixed

- Where `facilitator.mode` resolves to `auto` (`human` from any layer wins), a lane that passed its reviews arms its own merge, in `abcd build`, `abcd drain` and `abcd drain --drive` alike: its records commit takes a short review round of its own, and the pair that read the pushed head is the receipt the merge gate reads. A lane that did not pass stays open, naming the finding, and one whose records commit moves an issue's record its full round was not told of, or holds more than plain markdown, parks before any round. A contributor's pull request still needs an approval. (iss-2611051821551531)
- Where a merge queue gates the default branch, `abcd land` lists the pull requests queued or armed into it before it arms, and stops unarmed while the branch shares a commit not on the default branch with one of them, naming it and saying to run `abcd land` again after it merges or to rebase onto the default branch. A head the checkout lacks is fetched by its pull-request ref, and an unreadable listing or head arms nothing. (iss-2611031719581061)
- The shell guard's bundled registry refuses, among others, `git filter-repo`, `git filter-branch`, `git update-ref`, a `git replace` that stands one object for another, `git reflog expire`, `delete` and `drop`, `git prune`, a `git gc` given any `--prune`, `git push --mirror`, `git send-pack --force` or `--mirror`, `git fast-import --force`, `gh repo sync --force` and a `gh api` PATCH of a ref with `force=true` or `--input`, each naming what to run instead, a new commit among the choices. A plain `git gc`, a rebase and an amend stay allowed, the last two since a line cannot show whether its commits were pushed. (iss-2611041015338189)
- A routed implementer's finished work is collected by a later step. Where the run's state shows a runner was started for that await, at the implement stage or a validate round, a step reads its receipt and hands in what verifies through the check `abcd implement receipt` uses, even if the runner then exited badly, so no second runner starts over it. A receipt that does not verify stays in place while the claim stands and the step says to wait; a fix round's also needs a commit past the round's head, and a receipt carrying a hand-back is left to `abcd implement receipt`. (iss-2611031337115764)
- A lane built at a newer run-state schema leaves the run that drives it able to step: the writers a lane's abcd can reach (the gated waiter, `abcd implement status`, `abcd implement widen` and a drain's keep-alive) rewrite only the run's record and its date, keeping the schema version and every other byte. A state file above this abcd's version stays refused, unchanged, and the waiter names it. (iss-2611020719494343)
- Where the ruleset mirror names the queue's merge method, the queue watch's report of a dropped pull request quotes a re-arm command that carries it (`--merge`, `--squash` or `--rebase`), the same command the watch itself runs; where the mirror names none, the report says to arm the pushed head by the queue's merge method. (iss-2611031337128901)
- A drain that stops clears the judgement it awaited in the move that ends it, so its state and its answer say the same, and a later `--judgement` is told the drain awaits none. (iss-2610110915210571)
- abcd's own `make preflight` runs both test stages from one fixed check directory under `-trimpath`, so a fresh worktree reuses what Go's test cache holds for unchanged inputs from another worktree's check, and reports `reused N of M` for each stage. A test on the always-rerun list, or found reading past that cache, reruns on every check, and the hosted test steps pass `-count=1` and reuse nothing. (iss-2611011343052330)
- abcd's own release workflow sets `-timeout 20m` on its Test step under a 75-minute job, so each step's own limit fires first and a package past go's 10-minute default does not fail the job with no test failing. A scaffolded repository's release workflow keeps go's default limit under its 15-minute job. (iss-2611041016350835)
- The identity scanner reads an account that shares the product's name as one that identifies no person, so record text holding that name stays as written and a launch render on a clean tree does not hard-fail on it. The plugin's own install line is spared where the name stands before an at sign. (iss-2611041104094416)

## [0.16.1] - 2026-11-04

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

### Added

- **The load gate waits for memory as it waits for load.** While the system reports memory pressure at or above your floor (`load.memory_floor_macos`, `warn` by default, or `load.memory_floor_linux`, 10 per cent of the last ten seconds stalled by default, both in `~/.abcd.noindex/config.json` and never read from a repository), a preflight or a run through `abcd implement load --wait` waits, bounded as the load wait is, and the waiting line names the reading and the floor. Runs held by it are admitted one at a time with a settle period between them. `abcd implement load --site preflight` reports the same reading as a warning and never fails on it, and a reading abcd cannot take admits the run and says the floor was not checked. A test run outside the gate is not held. (itd-2611012048006057, iss-2611011737317454)
- **A practice run before a filled-in input counts.** The fourteen commands that read a filled-in `-json` input, `launch ship --changelog-json` and `ideate record` among them, take `--dry-run`: it checks the input through the real write's own plan, reports what would be written or why it would be refused, and writes nothing. `reading ingest` and `scribe ingest` leave the capture verbs' own checks to the real write, so a practice run of either that passes can still be refused there. (itd-2610301428390406)
- **`abcd drain` finishes its plan: a trust-rule hand-back writes its question onto the open issue, and an armed pull request is watched in the merge queue.** The `decision_needed:` marker is written in the checkout, uncommitted, so a person finds the decision it owes without the summary, and, once the marker is on the ledger the drain reads (origin's default branch where there is an origin), a later drain flags the issue until that line is taken out. A lane's landing step queues a pull request left outside the queue at `CLEAN` and reports one the queue dropped, naming the forge's reason and the failed check. The verb is older than this release: what it may take alone is set by the repository's accepted decision record, and it hands the rest back by kind. Each `abcd drain` makes one move and exits, and the fix is made by the agent or routed runner driving the lane through `abcd implement step`. `--json` and `--dry-run` give every issue's disposition; a run's text lists its lanes and hand-backs and counts the rest. (itd-82)
- **`/abcd:ideate --current-state ignore|consider`.** The person chooses whether the adversarial leg weighs what the repository's product ships today, and `ignore` is the default: the reviewers judge the idea as an ambition and list a delivery gap as what it implies building, never as a kill. The verdict payload must carry `current_state`, `abcd ideate record` refuses one without it, a verdict saved earlier included, and the record states the mode. (iss-2610310815034547)
- **`abcd implement widen`.** An issue lane's implementer runs it before it edits a path beyond the issue's `found_at`, adding that path to the lane's reservation; a live hold another copy has there backs it off with exit 3. A receipt is refused while the lane's branch changes a path the hold does not cover. (iss-2610311224444576)
- README parts can join a centred HTML header. A part whose opening mark continues an open block-level HTML block is written in an inline HTML form (badges as linked images, licence, links and contents as one line of links), an absent part beside an inline one joins its block, one with no part present goes after an HTML title too, and removing an inline part leaves no blank line. (iss-2610311544004033)
- `abcd lint site` gains a link-targets gate: every `/docs/` link on a rendered page, record pages included, and every redirect-map target must name a file in the built output. An output with no docs tree notes its `/docs/` targets as unjudged, and the site workflow's docs builds assert `site/docs/index.html` exists before the gate runs. (iss-2610252224215664, iss-2610311732391345)
- `abcd build --auto-plan` records why when its start digest cannot copy the checkout's index (not a regular file, too large or replaced), and the first plan-review step hands the lane back as not planned before any brief is written or review handed out, with a reason naming the index. (iss-2610312044551391)

### Fixed

- A project site on GitHub Pages carries its content policy in a meta element in each page, generated from the declared headers, and emits no Cloudflare files, where it was served with none of the headers that file declares. The protections a meta policy cannot carry, framing refusal and nosniff, are documented as lost on Pages. (iss-2610142036270003)
- An armed pull request no longer leaves the merge queue unseen. While a lane waits on the queue, each landing step and each drain move over a parked lane reads the pull request: one left unqueued at CLEAN is enqueued pinned to the pushed head, with auto-merge toggled once past a 30-minute grace when the forge refuses, and one the queue dropped is a terminal report naming the removal reason and the failed merge-group check, never re-queued into the same failure. (iss-2610090642376032)
- A runner that fails to start a role pauses the lane and says why, with the runner's first stderr line redacted, instead of handing the role to the host. Each later step retries one held role once on its runner, and `--route`, or `--restart` under a route, retries it at once, so a lane parked after a failed start can move. (iss-2611012047534449)
- A routed role is bounded by your `roles.<role>.timeout` (by default three hours for the implementer and one for other roles), its prompt names the bound, and the implementer's brief scopes its definition of done to what it changed, so an implementer is not killed at the hour while it runs the whole suite. (iss-2611012202511008)
- A routed role's clock stops while its process tree holds a waiter queued at the load gate. A killed launch keeps what its transcript shows it spent, or is charged one agent run, on its fallback receipt and in the run's tally. An implementer killed with commits past its base and its report written keeps its lane at its stage for its receipt, and is not counted as a failed start. (iss-2611021751406429)
- A lane is no longer stuck at land for a receipt that reports no model. The brief asks for the model, and the receipt check refuses a receipt naming none unless its runner reported one, which it then takes; a model the receipt names is kept, with a differing report recorded beside it. A lane whose receipt verified without a model takes its runner's reported model, or its corrected receipt file's, at the landing, with the run log naming the source. (iss-2611012309408370, iss-2611022247103872)
- A refused question or done outcome in a plain-terminal planning interview goes back to the interviewer before you see it, in its next brief, up to the repository's `interview.redrafts` bound (3 by default, 0 to 10), and the rows limit alone is a warning that draws the question. At the bound the question is shown repaired, and a done outcome or an undrawable question ends with a plain message naming what happened and the command to run again. (iss-2611011402496418)
- The newer-state refusals of a run and a drain give a source checkout's build its own remedy: run the command from this directory with the `scripts/abcd.sh` of a newer checkout, such as a worktree of `origin/main`, because `abcd update` does not change that build. (iss-2611010041545467)
- `abcd ahoy worktree prune` reclaims a merged, clean worktree that ran a verb: the notes archive skips the local tier's top-level `bin/`, whose built binary was over the archive's per-file cap and kept the worktree. (iss-2611022247131866)
- **GHSA-mv97-mfm5-r2wh, fixed in v0.16.0: the site deploys only what the default branch holds.** An account with push access could tag a commit that never went through review and run code of its own with the deploy credentials. The workflow refuses a release tag whose commit is not an ancestor of the default branch, the deploy takes its host configuration from the default branch, and `abcd site setup` admits only the default branch on the environments it creates. On an existing environment it reports a leftover `v*` rule and asks you to remove it. (iss-2610281753392222)
- **GHSA-xvvw-mwgc-9hc4, fixed in v0.16.0: `abcd update`, the bootstrap and `ahoy install` refuse a binary that names another release.** A new tag on an old `main` commit passed release provenance, so an update or a bootstrap installed the old build and raised the newest-release mark, and every genuine later release was then refused as older. All three now read the tag stamped into the build, and refuse a mismatch before anything is swapped or the mark is raised. (iss-2610280103491905)
- **GHSA-g78x-vpq6-c3w7, fixed in v0.16.0: refusals no longer repeat what was passed.** The error line, the `--json` error object and the refusal document of `build` and `implement` quoted operands and flag values, so a token a script passed through a variable could reach CI logs and session transcripts. Refusals name a value by its position, flag or role and the accepted form; exit codes and the error object's shape are unchanged. (iss-2610231113504812)
- **GHSA-36j9-hjfc-mhc9, fixed in v0.16.0: the person's own acts are refused under any program name.** The source-ledger flip to public citation was refused only under the name `abcd` or `go run`, so an agent could make it through a cross-compiled build, the wrapper script or a renamed copy and leave a record of a person's choice no person made. Review `abcd library ledger --list` for flips no person made. (iss-2610311100247143)
- **GHSA-hh27-mjhr-69m9, fixed in v0.16.0: `abcd reserve` consults the embargo store before it pushes.** A reservation for a held record published its id, the fact it was being worked and its footprint paths on `origin`. (iss-2610280103491547)
- **GHSA-gm2q-5m8j-4cx6, fixed in v0.16.0: the embargo store refuses a state file git tracks.** A state file committed to the default branch could pre-seed a new store, and a planted entry could exempt an advisory from `embargo check`. (iss-2610280103486084)
- **GHSA-xhp5-r9x9-h5fr, fixed in v0.16.0: a drain refuses a state file git tracks.** A repository whose history force-added one could have a drain publish hand-backs its runner never made, keeping other drains off those issues. Every reader of the local tier's state refuses such a file, and a lint rule refuses any committed file under that tier. (iss-2610282209509491)
- **GHSA-xw8g-gmm3-3m35, fixed in v0.16.0: a committed `.abcd/config/identity.json` symlink cannot hang a session.** Pointed at `/dev/zero` or a FIFO, it started an unbounded read in the session-start and subagent-stop hooks with no command from the person. (iss-2610280103495259)
- **GHSA-jr36-r49j-cmj2, fixed in v0.16.0: the native secret patterns cover more prefix-anchored vendor tokens.** npm, GitLab, Hugging Face, DigitalOcean, HashiCorp Vault, Shopify, PyPI and SendGrid tokens are detected, where `abcd capture` wrote them verbatim into the committed ledger when gitleaks was not armed. The same detector serves `decide`, the outbound-text check and the launch release scan. (iss-2610280103498613)
- **GHSA-w9wc-4mp5-v3jm, fixed in v0.16.0: the release scan judges every member of a gzip.** A token in a later member's header field was never matched and the file was listed as fully decoded, which took it off the not-verified list the person is asked to review. (iss-2610280103493414)
- **GHSA-f29r-fhfh-xhw3, fixed in v0.16.0: what is written into a packed lifeboat is secret-scanned.** `abcd disembark graveyard` wrote lesson prose in with no scan, so a secret an agent copied from history travelled with the lifeboat. A hard-fail finding now refuses the whole call and leaves the lifeboat as it was. (iss-2610280103488091)
- **GHSA-p9fx-jp4g-86hj, fixed in v0.16.0: the rules session ledger stays in the account's home store.** With no HOME or cache directory it fell back to a predictable path under `/tmp`, where another account could plant a ledger that silently suppressed rules a session should be shown. With no home folder no ledger is kept. (iss-2610280103492687)
- **GHSA-8rqx-7v43-wfpw, fixed in v0.16.0: the fork-workflow approval policy behind abcd's `external-review` check is on the record.** This is abcd's own CI configuration, not a released binary: a required check matched by name is bounded by that policy and by code-owner review, so the policy is mirrored in the repository's committed settings, where a change to it shows. (iss-2610280103488668)
- The install guide states the files setup chooses for the PATH line: it honours `ZDOTDIR` for zsh and, for bash on macOS, edits the first of `.bash_profile`, `.bash_login` and `.profile` that exists. (iss-2610310331279313)
- The README and the install guide document one short command that pipes the latest release's `install.sh` into `sh`, the installer doing the checksum, attestation and path-entry steps itself. The guide offers a hardened form of the same fetch beneath it and explains each flag, names `--bin-dir` and says the installer prints the PATH line when the install directory is not on PATH, and keeps the by-hand download as the audit path. (iss-2610240827243654, iss-2610251557562067)
- The generated CLI reference's `abcd library ingest` example is an HTML address the binary takes, not a PDF it rejects. (iss-2610252214522207)
- The v0.14.0 upgrade guide's lists of the menu's commands and the agents-only verbs say what v0.14.0 shipped, and point at the current set. (iss-2610310331282356)
- The README's sample status board no longer ends with a version line naming an old release. (iss-2610310331276186)
- abcd's own status-line tests widen git's budgets per case, so a loaded race runner no longer empties the row and drops an unrelated pull request from the merge queue. (iss-2611030857252735)

## [0.16.0] - 2026-10-31

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

### Added

- **Breaking: `abcd ideate record` takes only a version-2 verdict.** A version-1 payload is refused with a message naming version 2, and so is a verdict with a record id that does not resolve in any leg, a primary source that is not an https address, a filed source key or a record id, a grill with no hits and no recorded searches, or a claim marked verified whose only primary source is the idea's own. The grill records each search as its terms, places and count, and a claim checked only against the idea's own source reads quoted. Anything that writes verdicts moves to the version-2 shape the `ideate` command page shows; verdicts already on record are left as they are. (itd-2610141646454347, iss-2610141647304982, iss-2610141647307807, iss-2610141647313018)
- **Breaking: a reframed or split ideate verdict must say so.** A reframed verdict must carry its reframing and any other verdict must not; the record renders it under The reframing. Each reviewer is recorded under its own label with its own kill attempts, verdict and consulted sources, one idea per reviewer context, and a split between reviewers is refused unless the ruling that settled it names who ruled, the verdict and the reason. (iss-2610141647308358, iss-2610141647315880, iss-2610262154123870)
- **Breaking: the sites abcd builds publish no person's name.** The contributors page and `record.json` give human authors only as a count of people and of their commits: no author name, login or profile link reaches a page or the JSON, and the health page's same-author panel is withdrawn. A project site shows no git-history details (authors, declared models, commit counts or dates) and its build reads no git history. Anything that read author names or profile links from `record.json` must stop relying on them. (iss-2610291028185585, iss-2610150706489874)
- **A session left to work on keeps working while it has work.** `abcd mode autonomous` (optionally `--until <time>`) records once for the repository, with who set it and when it ends, that sessions work on while the person is away, and repeats it at every session start, compaction and prompt. A session that tries to end its turn with work it can still do alone is handed the next item, a question it would have asked is decided and recorded, and an act only the person may approve is queued with `abcd mode queue`; `abcd mode back` ends the mode and lists what was queued and any stop the host forced. When a git read passes its deadline, the owed-work reading is marked incomplete and the session is let stop. The mode grants nothing: what a session may push stays whatever the person's own instructions say. (itd-2610180912189125, iss-2610170619247185, iss-2610241911001655)
- **A repository says who merges, and abcd keeps to it.** `facilitator.mode` in `.abcd/config.json` is `human` (the default) or `auto`. With `human`, a maintainer's ready pull request waits for the technical facilitator's approval and abcd arms the merge only once it is given, whoever asks; with `auto`, a maintainer's pull request that has passed its gates and its review pair goes into the merge queue, or has auto-merge armed where the forge has no queue, and the status line says merging is autonomous. A contributor's pull request waits for a maintainer's approval in either mode, and `human` set on the person's own machine always wins, so installing abcd changes nothing about who merges. (itd-2610150602547271)
- **Private security reports stay private until their fix ships.** `abcd embargo` brings each private security advisory from GitHub into a private record on the person's own machine that never enters the public ledger, records the verdict and who gave it, closes on GitHub, with the explanation the person approved, an advisory judged not abcd's or not a vulnerability, and checks every commit message, pull-request body and record about to go public for anything that would give an advisory away. Once the release carrying the fixes is cut it shows the publication plan with each patched version; on one explicit yes it publishes one advisory, checks it went out as planned, then publishes the rest. Advisories have their own commands; the drain's rule is unchanged. (itd-2610112239022766, iss-2610090703514921)
- **abcd audits and applies a repository's GitHub settings.** `abcd ahoy --remote` reports, read-only, how a managed repository's GitHub settings differ from a safe baseline, one line per setting with what it is now and what it should be; `abcd ahoy remote apply` turns on what is missing on a yes and writes down what it changed. It never changes whether a repository is public or private and never requires a check the repository's own workflows do not run. Each required check is pinned to the one app observed reporting it, and a check whose source is unclear stays on any source and is named. A setting the plan does not offer is listed as owed, and a repository can ask for a setting to be left alone in its own reviewed config. (itd-2610290746077716, iss-2610121535283764, iss-2610290913450522)
- **A run records what it was actually run with.** Every model call, through the host, a command-line runner or a provider connection, records what abcd asked for (model, settings sent, prompt hash, harness version) and what answered (served model, provider, generation id, finish reason, token counts, cost); a field the route cannot show is named with its reason, never guessed. `abcd ahoy connect` verifies a new connection with a usage-in-stream request and, when the server refuses it with HTTP 400 or 422, asks again without it, writes `stream_usage: false` into the block it creates and says so; `--stream-usage` sets the value outright. (itd-166, iss-2608290811463906, iss-2610170934491794)
- **After a plugin update, abcd says what changed and offers the setup that waits.** The next session's first reply gives one line per release, from a short digest each release carries inside abcd; `abcd update news` prints those lines, and `abcd update news --full` gives the full summary: what waits on this repository and anything that now needs the person to act. When the update brings setup the repository needs, the reply offers to run setup again, which then asks only the new questions. Noticing the update reads only what is on disk, never the internet, and nothing changes without a yes. (itd-2610161616086564, itd-2610161617096084)
- **Every contributor commits as themselves.** Each person's commit identity is kept on their own machine, in the abcd home (`identity.json`, or `identity/<root-sha>.json` for one repository); the commit check, `abcd ahoy --identity` and the committed pre-commit gate hold commits to that record and never read a committed pin, so no contributor is told to commit under the maintainer's name. A commit made under a bot's or an AI tool's name is still refused, a mistyped email of one's own is still caught, and setup moves a committed `.abcd/config/identity.json` to its owner's machine. (itd-2610240918547728, iss-2610240830397793)
- **Setup installs the tools abcd needs for the person alone, checked.** A tool such as a secret scanner is installed with no admin rights into the person's own bin folder, as a download pinned in abcd's release and checked by sha256 (and, for gh, its signed build record) before anything runs; a copy the person already has is used, and setup says plainly how far each download could be checked. Homebrew is not the install step and no sudo advice is ever relayed. `abcd update` and the tool installer share one download rule, and each purpose reaches only its own hosts. (itd-2610240918594138, iss-2610240824571059, iss-2610242115122817)
- **Setup offers to put abcd's folder on the PATH.** When the folder abcd installs into is not on the person's PATH, setup asks once whether to add it to their shell settings, changes them only on a yes, never adds the same line twice, and undoes the change when abcd is removed; declined, the line to add is on the checklist at the end of setup. (itd-2610240919030303)
- **An opted-in project's record is built onto its own GitHub Pages.** When a public project switches it on at setup, its own release workflow builds the project's about page and development record at each release and publishes them on the project's GitHub Pages. Every page opens with a line saying it is the record of an abcd-managed repository, linking to the repository, and every word on it comes from the repository; GitHub hosts it and abcd runs nothing. (itd-2610091010348892)
- **The hooks can run the latest reviewed branch of a checkout.** A checkout listed in `dogfood-roots` in the abcd home (the checkout, a tab, the URL of a remote no agent can move, and optionally a tab and a branch, `main` when left out) runs, in every hook and through the command pages, a build of that branch's tip as the declared remote reports it; nothing in the checkout chooses it. Until that build is ready, or when it dies, the installed release runs. A remote on localhost or a loopback address is refused, a bracketed scp-like host is refused with its own reason, the store keeps every build a recorded tip names, and the docs name git's own inherited environment among what the build still takes from the account. (iss-2610070547057816, iss-2610121240517742, iss-2610121448005835, iss-2610121448010531, iss-2610121448011094, iss-2610121629141674)
- The brief session page asks for no relay address or token: it finds its relay from the repository's `relays.json` or the invite link, or is served by the host's own computer, signs in with GitHub, and opens on the brief's press release in plain words. (iss-2610161332024554)
- **abcd's closed-option judgements can run through a decision adapter.** The adapter answers with a value and a calibrated probability; it runs in shadow as a lab first, recorded beside the host's answer, and a research note turns a judgement over to it. Embark's lesson ranking is such a judgement: `abcd embark lessons` asks one score question per lesson and ranks by the scores, with term overlap breaking ties. (itd-2609221009495079, iss-2610262033055327)
- **The shell guard answers the permission prompts of agents abcd starts.** A headless claude launch whose role may use the shell carries `abcd guard approve` as the harness's permission prompt tool: a command the guard reads whole and clears runs, and anything else is refused with the guard's reason. While a build or drain runs for the checkout or one of its lanes, abcd refuses the host's approval prompt for a shell command it cannot check, telling the agent to rewrite it into plain checkable steps or skip it; it never grants one, and build and drain say so as they start. (iss-2610161612203555, iss-2610171110154902)
- **The shell guard refuses deleting a branch or removing a worktree it cannot prove spent.** A local or remote branch delete and a `git worktree remove` run only when the target is merged into origin's default branch, has no open pull request, is in no worktree and is held by no reservation, and a worktree must also be clean and in use by nothing; a check that cannot answer refuses. The person alone can allow one exact line once with `abcd guard allow`. (iss-2610241239492159)
- **The shell guard checks pull-request text before it posts.** Where a repository sets `outbound.forge: true` in `.abcd/config.json`, a `gh pr create`, `new` or `edit` whose body carries no `Assisted-by` line in an accepted form is blocked (`forge-text-disclosure`), and, where `outbound.declare_mentions` is also set, so is one whose title and body name an issue id that no `Resolves:` or `Refs:` line declares (`forge-text-mention`). The bundled COMMITTING rule names pull-request bodies beside commits. (iss-2609061525437969, iss-2610261152125261)
- **`abcd land` composes the pull-request body.** With no pull request open, it composes the body from the branch's commits (subjects and their `Refs:`, `Resolves:`, `Delivers:` and `Assisted-by:` lines), judges it with the shell guard's body checks, writes it to the local tier in a file named after the branch and its head commit, and prints the `gh pr create` that uses it; a body file already there is kept, judged and said so, so an edit survives a second run. `abcd land` and a build or drain lane's landing post `merging <item>` and push only once it is on origin, so a colleague's status read shows it before the branch exists there; a hand-typed `git push` posts none. (iss-220, iss-2610262229362789, iss-2610161645224876)
- **A release reservation holds every merge, including those armed before it.** `abcd reserve rel-vX.Y.Z` withdraws each auto-merge and merge-queue entry already armed, records each withdrawal on its branch, admits a merge only by `--admit`, refuses the cut while an unadmitted merge is armed, and re-arms exactly what it withdrew when the release ends; each act is commented on the pull request. The hold's hand remedy for a queued pull request points at taking it out of the merge queue or at `--admit`, and every hand remedy says that nothing re-arms what it disarms. (iss-2610222014550692, iss-2610230410049950)
- **Spent reservation branches are deleted from the forge.** `abcd reserve --sweep` judges each reservation branch and, under the reservation-sweep workflow's App token, deletes the spent ones; a branch whose tip is a plain release is spent at the next sweep once the take-over margin has passed, and any other tip still waits its age. The reservations ruleset names that App as its only bypass. (iss-2610142200389875, iss-2610281719275461)
- **`abcd peers` says which copy holds each reservation.** Each reservation names this copy, the other worktree of the repository on this machine that made it (by its folder name), or elsewhere. The reader's live reservations are counted by copy against `reservation.max_live`, with a warning from four fifths of it that every session and account on the same login counts toward one total; the cap refusal groups the held records by copy, and the own-copy overlap warning of `abcd reserve` names the other copy. (iss-2610161457209287, iss-2610231004140527, iss-2610290507526253)
- `abcd reserve` and `abcd build` warn when a footprint names a directory, giving its tracked file count, and a build reserves exactly the files its spec names. `abcd reserve` names each generated file a footprint shares with another live reservation, and that reservation's record, and a renewal or take-over of one's own hold names each held path the new footprint drops (`dropped_footprint`). (iss-2610230016544142, iss-2610282340087862, iss-2610290507512835)
- **A main checkout that two or more live sessions started in refuses writes.** The record writers (`capture`, `intent`, `decide`, `spec close` and the index generator) refuse there with exit 3 and name the worktree store, and the guard hook denies the host's own file tools a write there outside the local tier; the session hooks keep one occupancy marker per session. (iss-2610240859590333, iss-2610280051498465)
- **A load-gate waiter says who holds the gate and how busy it is.** Every waiting line names each holder ahead with its age and its process tree's CPU over the last ten minutes, said again every ten minutes while the gate stays shut; a holder whose tree has used no more than a tenth of a core for ten minutes is reported as quiet, on the waiters' lines and on its own stderr. It is a report, not a diagnosis: nothing is signalled, and a tree of short-lived children can still read as working. (iss-2610241457170255, iss-2610241419324875)
- `abcd drain --skip <iss-N|path> --reason <why>` holds back an issue, or every issue whose `found_at` lies in a path, for the drain in progress; each move passes it over with the reason, `--unskip` lifts it, and the list clears when the drain ends. (iss-2610090642385898)
- `abcd implement step --route <role>=runner:<name>[@<provider>/<model>]` runs one step's role on a named runner and allowlisted model, refusing an unknown or disabled runner and an unlisted model before anything is written, and records the route in the role's receipt. (iss-2610161801358637)
- A machine provider block on an OpenRouter base URL can pin a model to exactly one upstream provider and one quantisation (`oracle.api.<provider>.pins`, with fallbacks off and data collection denied); each call sends the provider routing object and records it as the provider pin, and with `read_generation: true` the generation is read back after each call to record what served it. (iss-2610161734413178)
- A machine provider block takes a local pin per model (runtime, version, weights digest, quantisation, context length, KV-cache type, and on llama.cpp the GGUF file's name); the server is probed before a pinned route runs, a mismatch is refused naming the fix, and the record carries the pin and what the server reported. A runner route whose provider is a block on this machine records `local: true` and lists the local fields, as not configured when there is no pin. (iss-2610161734428291, iss-2610171545099084)
- `abcd intent ready` and record-lint (`spec_steps_serial`, a warning) flag a multi-step spec with no `needs` line, and planning asks for each step's needs, so steps that do not depend on each other are not held one behind another. (iss-2610230016561927)
- Two waiters in one copy renew its reservations in turn under a per-copy lock, so the second finds nothing due rather than reporting the first's renewals as failures. (iss-2610270659564789)
- The preflight's govulncheck scan, on a branch that changes no dependency, also scans the fork point and only warns when the fork point reports every finding the branch does; a finding only the branch reports, or a fork point that cannot be scanned, stops the preflight. (iss-2610262259078996)
- A command abcd stops when its context ends is reported as stopped by that context, even when its pipes close before the wait sees the end. (iss-2610310054494441)
- The setup command page and the brief's identity, site, embargo and ideate chapters state what abcd does now: the settings mirror is read by a reviewer, the identity move says what keeps a record and what blocks it, uninstall reports the shell-settings line it removes, the update, ideate and embargo pages say what abcd does, and the embargo triage example names a role. (iss-2610301916124914, iss-2610301918307812)

### Fixed

- **A preflight waits for its turn as one whole run.** `make preflight` takes the load gate once for the whole run: a queued run does no lint, eval, build, vet or test work until the gate admits it, so the runs waiting never add to the load the running one is judged by. Whole runs are admitted as many at once as `load.preflights` allows (one by default), the setting is read again at every look so a change reaches runs already queued, the wait's report names the value it judged by and where it came from, and a records-only change takes a shorter preflight that waits at no gate. (itd-2610262127138979, iss-2610241537197997, iss-2610241414124940)
- **Reservation and announcement commits name no login.** Their trailers and the status branch name carry an opaque holder id, minted once per machine account and kept in the abcd home, and holds made before are still read as the person's own. A copy on an older release reads the new holds as held until it updates, and a person running two versions renews only from the new one; a hosted or ephemeral session keeps one id by setting `ABCD_HOLDER_ID`. (iss-2610290809526033)
- **Closing a session keeps its transcript.** The SessionEnd hook runs no git: it stages the raw transcript by session id into a machine-level pending folder, and the next session start (or a history drain) files, redacts and stores it, so the host does not cancel the hook on a loaded machine. A transcript that cannot be placed is named and kept, `abcd history discard --pending` removes one by hand, and a person on an older plugin gets this with the plugin update. (iss-2610241519088123, iss-2610281259462058)
- **A lapsed hold is lifted without a person.** Every release-hold line names when the hold lapses, and once it has, nothing holds the merge; `abcd status` and `abcd peers` name an expired release reservation with no tag on origin as a lapsed cut holding no merge, with how a cut resumes, and the prompt hook names each lapsed cut once, so a crashed holder's cut is not relayed as live. (iss-2610241104098581, iss-2610241107191205)
- A reservation stays live while its holder waits: `abcd implement load --wait` renews the caller's own live reservations from this copy once each is half through its lease, while it waits and while its command runs, `abcd implement status` renews the runs it shows, and a build's lapsed reservation revived later is judged against the person's other copy only on the files the run's lanes changed. (iss-2610170926295770, iss-2610261837062463)
- Each test stage of `make preflight` gives every package a 40-minute budget, doubled when the one-minute load passes one runnable per core as the stage starts, so a loaded machine's unit stage is not killed at twenty minutes with no test hung. (iss-2610241911052191, iss-2610250007404944)
- A preflight queued at its race gate takes no first-gate slot until its race run starts, so another preflight's unit stage can run meanwhile; `load.preflights` takes 1 to 4 and is described everywhere as how many whole preflight runs the first gate admits at once, with one race stage able to run beside them. (iss-2610282016250805, iss-2610290033556553)
- The load gate's queue stays first-come-first-served after macOS process ids wrap: every waiter that started earlier counts as ahead whatever its pid, and a wait stops counting waiters from an older abcd that cross it once they alone have held its gate shut for five minutes. (iss-2610222125175640)
- The load gate refuses, without waiting, a preflight's test or race stage, and any command run through `abcd implement load --wait`, while the volume holding the Go build cache or the worktree store has less free space than its floor (4 GiB per preflight admitted at once, 8 GiB at least), naming each low volume and offering a trim of build-cache entries unused for two days. (iss-2610281502581386)
- The load gate's waiting line names, by pid, the `go test` runs outside the gate that keep the load up, and the LOAD rules domain teaches gating a package's tests. (iss-2610241130157455)
- The ruthless, docs-currency and security reviewer definitions run no tests, builds or project code and ask the author for gated test evidence, so a review on a shared machine adds no ungated test run. (iss-2610272027437423)
- A git command run under a deadline ends at that deadline: the partial-clone guard's version probe and config read take the caller's deadline (30 seconds where there is none), and a deadline-bound read takes git's whole output before waiting on git, so an answer git gave is not lost on a loaded machine. (iss-2610110253059544, iss-2610181802344551, iss-2610272041031418)
- A burst of sub-agent stops on a loaded machine stages every transcript: a failed git lookup is retried within the hook's budget rather than read as no repository, and a transcript still not staged is counted in a marker that `abcd history staged` reports. (iss-2610051434156079)
- A session started with `--name` makes the session-start hook ask git nothing for it. (iss-2610152324354563)
- `abcd reserve`, the release hold and `abcd peers` name a sibling worktree on this machine as that worktree rather than as another computer, from one reading of the worktrees: siblings whose folders share names read by the fewest trailing folders that tell them apart, the ceiling counts siblings by copy key, and the cap refusal names copies from each holder's own live tips and says why the worktrees could not be listed. (iss-2610250013552001, iss-2610272352153282, iss-2610272352168723, iss-2610272352179242)
- Reading the reservations (`abcd peers`, the status line, the sweep's dry run) writes nothing into the git object store. (iss-2610231038335615)
- `abcd reserve` drops a footprint path named twice, so a renewal that repeats the held footprint stays under the message size cap. (iss-2610290507514841)
- A build reserves each entry of a spec's Footprint packages line by its leading path, dropping a trailing note and not splitting on a comma inside it; an entry that is still prose refuses the start, naming the spec and the entry. (iss-2610241549334990)
- abcd reads the generated-file declarations in `.gitattributes` as git does: a blank or comment line decides nothing whatever bytes it holds, so a non-ASCII comment does not void every declaration. (iss-2610172133042562)
- `abcd build` counts a peer as holding an intent only when it holds the record in another folder and changed it since their merge-base, so an old local branch carrying the default branch's unchanged copy does not block a build. (iss-2610222008081888)
- The implement loop's landing marks a lane's spec step landed in its records commit, so `spec close --remainder` and a fresh `abcd build` do not carry or reopen steps that already merged. (iss-2610110918418459)
- Two implement runs started in the same second list in start order, so a handed-back run is not read as the newer one and a record read is not refused as two runs in progress. (iss-2610261622501094)
- A drain state written by a newer abcd is refused as a newer abcd's, telling the person to run that abcd and keep the file, rather than as a file that does not parse. (iss-2610230223231843)
- The pre-push hook passes an empty-tree reservation or announcement pushed from a shallow clone, such as a hosted session's, and still refuses a push that changes a file, a rewrite, or a range reaching past the shallow line. (iss-2610171249310666)
- Hosted cloud setup gives the normal user it creates a read-only, root-owned copy of each proxy CA bundle that user cannot read, so networked git works as that user; TLS verification is never turned off. (iss-2610171249334225)
- The cloud hand-back's closing line says the report could not go with the work, which holds for every fallback to the tracking issue, rather than saying a push failed. (iss-2610170926360632)
- The cloud launch connector refuses an environment id that is not self-hosted before it asks the host, saying why; only a self-hosted environment can be started this way. (iss-2610222040438242)
- `abcd embargo publish` plans an advisory from the fix commit its private record names when the release carries no public record of it, and prints the command that restores the record after publication. (iss-2610171250466572)
- Embargo intake and every publication plan read each held advisory's state on GitHub, so an advisory published outside `abcd embargo publish` is recorded as published and released from `abcd embargo check`; a close is recorded only under a verdict that ends the private track. (iss-2610171250479046)
- `abcd embargo check --range` reads a merge commit for the lines it adds against every parent, so text a merge of the default branch brings in is not judged as the branch's own, and an advisory id no store holds passes when GitHub lists it among the repository's published advisories. (iss-2610290504257814)
- A verdict abcd leaves to the person, such as embargo triage, is asked with each item's evidence, the verdict the evidence supports and why the others do not fit, and is recorded only on the person's yes. (iss-2610241103012197)
- A status move such as `abcd capture resolve` writes the record at its new path with the mode it had, so a record kept 0600 in the embargo store stays 0600 and the embargo verbs keep reading the store. (iss-2610181517504705)
- Setup saves each config value on its own: a value deferred with decide later, or answered with something setup does not write, stays unset and is listed as remaining, while every answered value and every value passed by flag is written, in a full `abcd ahoy install` and with `--only-waiting`; a refused deep-scan answer draws a note naming the accepted answers and `--scan-deep`. (iss-2610020700263496, iss-2610170930394303)
- **A clone whose committed git hooks do not run is named.** Session start says so, on stderr and to the session, and setup asks at a terminal, as its own question, to set `core.hooksPath` to `.githooks`, listing the command when it cannot ask; setup does not report clean while the committed hooks do not run. (iss-2610241133284600, iss-2610241134315056)
- Setup asks about the commit identity as its own question at a terminal, never listed under or declined by the settings approval. (iss-2610240824005655)
- Setup run from a plain terminal offers the abcd download before the status line, and does not ask about the status line when it cannot be wired. (iss-2610240823574047)
- abcd reports the install mode from the copy the recorded PATH entry names when no plugin root resolves, so a working README install does not read as nothing installed. (iss-2610240916382802)
- In a source checkout of abcd, a `go run` build of the checkout being installed is treated as current, so `abcd ahoy install` does not refuse it as a stale binary. (iss-2610240824047504)
- The staleness line of bare `abcd ahoy` and `abcd --version` names what it compared against: the checkout tip for a source build, or the plugin manifest pin for a pinned install, with `abcd update --check` named as the way to compare with the newest release. (iss-2610040758303107)
- `abcd ahoy remote apply` names the settings it already changed on GitHub when it refuses after one, instead of saying nothing was changed. (iss-2610072347230409)
- `abcd ahoy install` leaves out of its `.gitignore` block any entry the file already lists in force, so no entry is written twice. (iss-2610020704152047)
- `abcd site setup` creates the site-render and site environments admitting only the default branch, reports an existing tag rule as one to remove, and the workflow it writes runs a published release from the default branch. (iss-2610281754577313)
- A step whose chat call to the person's own model server never got an answer falls back to the agent harness, saying whether a size count or model listing had already reached the server. (iss-2610090701491123)
- The opencode runner leaves the served model empty and listed as not reported, since its run mode names none, rather than recording the model it asked for as the model that answered. (iss-2610161709506207)
- The shell guard reads a syntax check such as `bash -n <file>` as running nothing, so a script that a run would refuse can still be checked; startup files are still judged. (iss-2610262219309883)
- The shell guard's forge-text check reads a short-flag cluster as gh does, so a body given behind boolean shorthands, as in `gh pr create -db '<text>'`, is judged. (iss-2610262229344994)
- `abcd capture`, and the consistency ingest for every finding it files, hold a record's body to the site renderer's check before writing, so a body the renderer refuses is refused at the write rather than at the next gate run. (iss-2610261616580903)
- A consistency report too large for the reviews board keeps its header and findings table in `00-summary.md` and writes each finding in full to `01-findings.md`; a pass whose table alone is too large is refused before any finding is filed. (iss-2610261651489204)
- The reflect seed treats an owed review marker as not audited and lists the intents the cut moved to next; an Audit Notes section with no marker counts as audited only when it names the acceptance criteria and gives a verdict on them. (iss-2610241431221889)
- abcd reads a checkout's local-tier state only when git tracks none of it, and record-lint refuses a change that tracks a file there. (iss-2610282211249070)
- `abcd ideate record` writes the private store when no visibility flag is given, `--public` stays the opt-in, and `/abcd:ideate` states that default instead of asking before every run. (iss-2610300838089246)
- The comments on capture's promotion request say its grounds are optional, as the code reads them. (iss-2610110915232822)
- abcd's repository names no organisation member in its tracked files: it carries no code-owners file, mailmap or committed identity pin, the citation names the organisation, and the scanner and test fixtures use personas. (iss-2610290855523061)
- abcd builds on Go 1.26.10, which carries the standard library's fix for GO-2026-6809 (crypto/x509: distrust compromised intermediate certificates), and every CI setup step and the preflight read that version from `go.mod`. (iss-2610222018028530)
- A release's notes do not describe a fix to a surface no earlier release had as a Fixed line: the cut marks a record whose path the previous tag did not hold and lists the commands that tag lacked, and the changelog ingest refuses a Fixed line citing such a record. (iss-2610172148157726)

## [0.15.1] - 2026-10-17

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

Targeted and not shipped in this release, so each targets the next release (`next`): itd-2610112239022766 (targeted `next`).

### Added

- **Sessions name themselves.** Each session takes a persona name at its first prompt (Alice, Bob, Carol and on through the repository's persona list), shown in its status line, its prompt border and the session list other sessions message it from. A name the person gave keeps, a resumed or compacted session keeps its name, and no two live sessions under one account on the machine share a name, even in different repositories. Naming works on macOS and Linux; where it cannot, a session starts unnamed and is never blocked. (itd-2610111707085098, iss-2610111701536641)
- **A drain runs unattended.** The drain's judgement of each remedy is a drain-judge role on the runner routing, answered and taken in one move with abcd computing the remedy digest, so no person writes the answer by hand; `abcd drain --take-over` moves a person's own reservations from a lost copy, such as a restarted hosted session, as the drain reaches them. (itd-2610161016401115, iss-2610161015422306)
- `abcd peers` lists each live reservation's drain stage and each holder's hand-backs of the last day with their kinds, so a person can see what another account's drain is doing. (iss-2610161015434746)
- A running drain takes a new `--pace`, `--sub-agents` and `--fix-rounds`, applied from the next lane and from the next stage of the lane in progress; a handed-back issue whose record changed on origin is judged afresh, and an old handed-back run no longer passes its issue over. (iss-2610161015457468)
- `reservation.max_live` in the person's own `~/.abcd.noindex/config.json` sets the per-person reservation cap, from 1 to 100 and ten when unset; it is read from the machine layer alone, and the cap refusal names the setting. (iss-2610170717515674)
- A release cut is held by a reservation of the release, `rel-vX.Y.Z`: every other session's landing step, the implement loop's land fence and `abcd land`, reads it and refuses to merge while it is live, and `abcd peers` shows the hold. (iss-2609091037191879)
- A bundled `SCRATCH` rules domain tells an agent that the host's scratchpad holds only a turn's throwaway files, because it does not survive a reboot or a new session, so anything a later turn, session or agent reads goes in the main checkout's local tier or under `~/.abcd.noindex/`; and that before writing a helper script it checks whether an abcd command already does the job. (iss-2610161501104088, iss-2610161614039496)

### Fixed

- **Drains on several accounts share the work.** Each drain move fetches origin and plans from what origin's default branch holds, never from a checkout that has fallen behind; the dry run names its view's age, the commits behind and the issues finished there, and a reservation of an issue already finished there backs off. (itd-2610161016394967, iss-2610160957404827)
- A drain reserves an issue before it asks for the judgement over it, passes over an issue or footprint another copy holds with no judgement and no fetch, and takes each group of the queue in its own order, file-scoped issues first, so several drains no longer all judge the head of the queue. (iss-2610161015387318)
- A drain's hand-back is recorded on origin, so every account's drain passes over the issue until a person changes its record; an issue whose related intents name an intent is handed back as promoted and is not judged or promoted again. (iss-2610161015370582)
- At the per-person reservation cap a drain move waits for a pull request to merge instead of refusing, keeps the judgements it was given and names the pull requests waiting; the cap's refusal advises waiting for a merge rather than releasing a reservation. (iss-2610161015371794)
- Every drain move renews the lane in progress at half its lease, so a lane the host pauses keeps its reservation, and the landing checks the reservation before its push, so a lapsed lease taken over by another account pushes nothing and opens no duplicate pull request. (iss-2610161015393523)
- A fresh reservation refuses when origin is a fork, naming its parent and the command that repoints origin, rather than reserving where no other account looks; renewals and releases never ask, and a forge that does not answer warns and lets the reservation through. (iss-2610161015400509)
- A sibling worktree or branch the drain cannot read stops the move once, naming it and the repair, instead of making every issue read as held by someone else. (iss-2610161015397586)
- A drain whose remaining eligible issues are all held by others waits, says when it looks again, names the holds and keeps its judgements; it stops as empty only when nothing eligible is left, held or not. (iss-2610161015422836)
- A drain lane's reservation narrows at its landing to the files its branch changed within its footprint, so an issue scoped to a whole directory no longer locks other accounts out of every file under it; the lane re-reserves its whole footprint before a fresh round. (iss-2610152125101468)
- **A stuck drain lane hands itself back.** A lane that keeps refusing is handed back as stuck after three identical refusals or sixty minutes at one stage, or at once when the refusal cannot change; its reservation is released and the drain takes up the next issue. A wait by design is never counted as a refusal, and `abcd implement step --discard` ends a stuck lane's run. (itd-2610161016391855, iss-2610161015368630)
- Each drain move reads every lane parked at landing from one listing of the person's pull requests: a closed one is handed back and its reservation released, a conflicting one is no longer renewed and is named, and an open one is renewed and named as waiting. (iss-2610161015381750)
- An issue lane merges origin's default branch before its push whenever it has moved; a conflict on files declared as generated goes back to the implementer to regenerate, any other conflict hands the lane back naming the files with nothing pushed, and a waiting pull request that starts to conflict on generated files alone syncs again. (iss-2610161015410527)
- Every lane a drain opens starts on the drain's own pace and sub-agent ceiling, not only the first. (iss-2610161015417715)
- A drain move that cannot fetch origin or read its default branch waits on the outage schedule instead of refusing. (iss-2610161015448977)
- Reservation acts ask the forge who the person is once per process rather than on every act, and ask again after an account switch, a login or a logout. (iss-2610161015433495)
- The pre-push hook reads every pushed commit exactly as it is stored, so the reservation and status checks judge the same files the push sends. (iss-2610160518331794)
- The embargo store is found from the root commit of origin's default branch, so a checkout whose current branch has a different history no longer misses the store and reads nothing as under embargo. (iss-2610160518336434)
- A hosted cloud session sets its clone's author identity from the environment's forge token before any commit, so its commits carry the person's identity rather than the host's default one; it says once when it cannot, without showing the identity the container came with. (iss-2610152046379890)
- The cloud launch connector recognises a refused start even when the host's answer spreads its error over more than one line, so a refused start is no longer reported as started. (iss-2610170635209097)
- A cloud hand-back run twice with an unchanged report no longer reports a refused commit: a report that is already the branch's last commit is pushed as it stands, and one an earlier commit holds falls back saying so. (iss-2610161458426987)
- The load gate queues waiters by when they started rather than by process id alone, so a waiter is no longer starved once the machine's process ids wrap. (iss-2610161634043273)
- `abcd land` asks origin for its default branch when the checkout's own record of it is stale or missing, instead of refusing and handing the person a manual step; a forge and origin that disagree, or an origin that cannot be asked, still refuse, and the default-branch refusal no longer carries an unrelated hint. (iss-2610161831078335)
- `abcd peers` judges each release hold by the same rule as the landing steps, so in a checkout without its local tier it no longer lists as holding merges a release hold that `abcd land` does not count; `--json` release holds carry `own` and `unsighted`. (iss-2610160415393242)
- A status fetch reads an app's push to a status branch as an app's, so the branch is no longer asked about again on every fetch with a line saying the record does not yet name its tip. (iss-2610161928560772)
- The shell guard refuses a `bash -c` or `sh -c` script built from variables that deletes files, and its refusal and the `SHELL` rules give the rewrite, so an agent writes a command the host can check instead of stalling at the host's permission prompt. (iss-2610161612200864)
- The asking rules tell an agent to redraft a refused or over-limit question silently, so the person sees only the finished question. (iss-2610161734179773)
- The launch hook-compliance gate judges a hook file's mode only where the hook text executes it, so a script run through `sh` or `bash` is no longer reported as not executable. (iss-2610160608456302)
- The `abcd ideate` refusal of a malformed grill citation lists `dcn-N` among the citable forms, as the citation grammar accepts it. (iss-2610160608457651)
- The inbox's promotion rewrite writes a sender's `dcn-N` id as one word, as it already did for the other record families, so it never cites abcd's own decision record. (iss-2610160608389169)
- `abcd update --help` says build provenance is pinned to abcd's release workflow on main, as the verb requires. (iss-2610160608453195)
- The update command page's by-hand provenance check carries `--deny-self-hosted-runners`, matching the check abcd itself applies. (iss-2610160608442201)
- The reservation status tests allow a fixed tenfold slack on their timing bounds and log the measured time, so they no longer fail on a heavily loaded machine. (iss-2610170730017996)
- The press release of the reservations intent no longer quotes a persona saying a person's copies never lock each other out; it now says what shipped, that moving a piece of work from one of a person's copies to another is one flag. (iss-2610160608451996)
- The design brief's update chapter describes the verb as it shipped: it names every network reach (the launch preview and release cut when they read a published baseline, and GitHub's API and Sigstore's TUF repository for the provenance check that update and an ahoy installation both make), the build-provenance verification beside the checksums, the `attested_by` receipt field, the newest-release mark with its `older-than-mark` refusal, and all three refusals that arrive after dispatch. (iss-2610151422073042, iss-2610151422075372, iss-2610151422083596, iss-2610151422086989, iss-2610151422089301, iss-2610160608419844, iss-2610160857121531)
- The design brief's configuration chapter names every key the binary reads, `reservation.github_username`, the consistency keys and `readme.parts` among them, lists the README question among those install asks, and says the bootstrap hook holds its download to the build-provenance policy as well as the checksums. (iss-2610151422111534, iss-2610160608423720, iss-2610160608426210)

## [0.15.0] - 2026-10-16

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

Targeted and not shipped in this release, so each targets the next release (`next`): itd-2610112239022766 (targeted `next`).

### Added

- **Reservations on the shared remote.** When an agent starts on an item, abcd reserves it for the person the agent works for, as a branch on `origin` (`abcd-reserved/<record-id>`) that nobody merges, so everyone who works on the project sees it from any computer or cloud session. `abcd build` reserves the intent it starts, `abcd drain` reserves each issue it takes, and `abcd reserve <record-id> --footprint <path>…` (with `--release` to give it back) covers work started by hand. Every reservation names the paths the work expects to change; one held by someone else, or one whose paths overlap a live reservation, is refused naming who holds it and until when. A reservation lasts two hours, is renewed while the work goes on, and stops counting once its record is terminal on the default branch. `abcd peers` lists every reservation with its holder, footprint, expiry and state, and `build next` passes over an item another person holds. (itd-2609091034175565)
- **Every decision is its own record.** A decision is now one minted `dcn-` file in the flat folder `.abcd/work/decisions/`, so two branches that each record a decision merge with no conflict and no merge attribute. `abcd decide` with no operand and the site's Decision log list every decision, newest first. Breaking: abcd's own `.abcd/work/DECISIONS.md` is gone, with its entries converted to their own files and every link to it rewritten, and the decisions-append gate is retired, so anything that read or linked the single file must follow the decision's own file instead. A repository abcd manages keeps its existing `DECISIONS.md` untouched as frozen history and records new decisions in the folder. (itd-2609151138388536, iss-2609100507439414)
- **`abcd decide "<text>"` records a decision; `abcd decide --adr "<title>"` mints an ADR.** Breaking: the bare form no longer mints an ADR, so a script or habit that ran `abcd decide "<title>"` for an ADR must add `--adr`. An earlier release's binary still mints an ADR for the bare form. (itd-2609151138388536)
- **One outbound opt-in.** `ahoy install --outbound` turns on both the commit-message check and the shell guard's forge-text check at once. Breaking: `--outbound-hook` and `--outbound-forge` are removed and refused at exit 2 with a message naming `--outbound`, writing nothing; pass `--outbound` instead. A repository that recorded only one half under the old flags is reported, and the next `ahoy install` completes it under the settings approval. (iss-2610152024327989)
- **`abcd land [<branch>]` lands any branch, not only a build lane.** It skips the gate when a preflight receipt names HEAD, otherwise runs `make preflight` in the branch's checkout and requires HEAD unchanged and a receipt, then plain-pushes the branch to `origin` with hooks on, never forced and never the default branch. `land.push` (default on) turns the push off from any config layer, and `--no-push` for one run; when off, it prints the push command and names the layer. (iss-2610150524235929)
- **`abcd land` queues a ready pull request straight away.** After pushing, it arms the branch's open pull request and confirms it is in the merge queue, never waiting on earlier entries and never changing the repository's or the queue's settings, so the queue can build as many entries at once as it is configured to. `land.enqueue` (default on) and `--no-enqueue` switch it off. It opens no pull request: with none, it prints the command that opens one. Where no merge queue gates the default branch with a required approval, it says the merge is left to a person. (iss-2610150524246898)
- `ahoy install --outbound` now sets this clone's `git config --local abcd.binary` itself, to the absolute path of the abcd copy on PATH that the same run verified, so the commit-message check runs without a hand step; it writes nothing, and says why, for a copy that did not verify, the dev shim, a relative path or a copy inside the working tree, and leaves a value the person already set. Where no hooks path is set and no `commit-msg` hook exists, it also installs abcd's commit-message hook in the shared git directory; it never replaces an existing hook, never sets `core.hooksPath` and never touches global config, and otherwise saves the hook under a name git never runs and says how to call it. (iss-2610152024267547)

### Fixed

- `abcd land` no longer has to be run twice after a push that moves the branch: it re-reads the pull request's head every 2 seconds for up to 30 seconds and arms once the forge shows the pushed commit, and on timeout it still stops and says how long it waited. (iss-2610151855227496)
- A pull request the land step leaves waiting on a person now keeps its reservation on the shared remote for a day whether or not the checkout has a ruleset mirror, instead of losing it after two hours without one, when a colleague's drain could take the record and redo the work. (iss-2610152020234609)

## [0.14.2] - 2026-10-15

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

Targeted and not shipped in this release, so each targets the next release (`next`): itd-2610112239022766 (targeted `next`).

### Added

- **The shell guard can check text before it reaches the forge.** `abcd ahoy install --outbound-forge` opts a repository in: the title, body and body file (`--title`/`-t`, `--body`/`-b`, `--body-file`/`-F`) of a `gh pr` or `gh issue` create, new, edit or comment command are checked before the command runs. This adds two reserved guard ids. A live agent-session URL or a tool attribution footer blocks the command under `forge-text-outbound`, without echoing the text. Text the guard could not check warns under `forge-text-unread`: a body file it cannot read or place, a body file written earlier on the same line, a broken `pii.json`, or a line carrying more than sixteen texts. The check is never on by default, is recorded as `outbound.forge: true` in `.abcd/config.json`, and is separate from `--outbound-hook`. It does not cover `--body-file -`, `--editor`, `--web`, `--fill`, `--template`, posting from inside a script the line runs, `gh api`, `gh pr review`, `gh release`, `gh pr merge --body`, or any forge client other than `gh`. For those, re-read what was posted. (iss-2610142210511831)
- **An opt-in commit-message gate for managed repositories.** `abcd ahoy install --outbound-hook` adds a committed commit-msg hook. It runs `abcd lint outbound` and refuses a commit message carrying a live agent-session URL or a tool attribution footer. The hook is never installed by default. It runs only the abcd named by an absolute path in `git config --local abcd.binary`, never one found on PATH or in the working tree, and it lets the commit through with one warning when none is usable. Set `abcd.binary` and `core.hooksPath` by hand in each clone, because `ahoy install` writes neither. The hook checks commit messages only; forge text is the `--outbound-forge` check. (iss-2609250834251447)
- **abcd's home keeps itself out of a dotfiles repository.** The first abcd command that runs with `~/.abcd.noindex` in place writes `~/.abcd.noindex/.gitignore` holding `*`, readable by your account alone. After that, a `git add -A` in a home folder kept in git stages nothing abcd keeps there. abcd writes the file once: if you delete it, abcd leaves it deleted, and that is how you let your home repository track abcd's home. The status line never writes it. In a read-only home, the command still runs and prints one line on stderr saying the file was not written (no line under `--json` or in a hook call). The file does not untrack anything your home repository already tracks, and credentials are still refused inside any git working tree whatever the file says. (itd-2610140858048004)
- **`abcd ideate record` asks whether a verdict is private or public.** It takes exactly one of `--private` or `--public` and refuses without one, so a call without either now stops instead of writing. A private verdict goes, readable by your account alone, to `~/.abcd.noindex/ideas/<root-sha>/`, with no decision-log line. A public one goes to `.abcd/development/research/ideas/<root-sha>/`, with its `DECISIONS.md` pointer. `/abcd:ideate` asks the question before its first leg. (iss-2610090740139804)
- **Each finding in a release receipt is fixed, invalid or deferred, and a deferral needs its own record.** From release-gate manifest `schemaVersion` 2, a finding in a release review receipt is `fixed`, `invalid` or `deferred` and nothing else. A deferred finding names its own open issue record in a `record` field. A missing, closed, symlinked or shared record is refused, in CI and in `abcd launch receipts` alike. (iss-2610142025108700)
- **The guard blocks stopping whatever holds a port or a file, as it blocks stopping by name.** It has two new bundled blockers. `fuser-kill` covers `fuser -k` and `--kill`, in any flag cluster. `kill-by-holder` covers a kill handed what `lsof` or `fuser` prints, through a substitution, `xargs` or a shell string. Each blocker names the alternative: the recorded pid or your own process group, or, for a peer's process, messaging that session or asking the person. Looking stays allowed (`lsof -i`, `fuser` without `-k`). (iss-2609262259360005)
- **The guard blocks `kill-port` and sees through package runners.** `kill-port <port>` now blocks as stopping by holder does, under a new `kill-port` entry that names the same alternatives. `npx`, `npm exec` (and `npm x`), `pnpm dlx` and `yarn dlx` are read as wrappers whose first operand is the program, with any version spec read off the name. So a blocked command run behind a package runner is blocked too. (iss-2610112232319827)
- **RepoPrompt over MCP as an opt-in reviewer route.** With `oracle.review = rp` in the repository's or the machine's abcd configuration, a `build` lane sends its ruthless and security reviews to RepoPrompt over MCP and records each verdict as it records any validator's. When RepoPrompt is unreachable, the host's own agent runs the review and the receipt says that the review fell back and why. Without the setting nothing changes, and abcd never spawns, installs or configures RepoPrompt. (itd-6)

### Fixed

- `abcd peers` skips the embargo store without reading it and counts it without a path. A private record kept there, title included, is no longer shown to every local session that runs `abcd peers`. (iss-2610120751478299)
- Deleting the release-gate manifest no longer silently reverts `record-lint --release-gate` to its pre-manifest rules. The gate now refuses a release whose tree has no manifest when an older release tag's tree had one. A repository whose releases never had the manifest keeps the pre-manifest rules. (iss-130)
- `abcd build next` refuses, at the pick stage with exit 2, any run count you name that differs from a live series' own, `--max 1` included. Before, it continued the series. An explicit `--max 0` is now refused with exit 2 and the same words as a negative count (a run count is 1 or more). A call that names no count still continues the series. (iss-2610120925509505, iss-2610121210280182)
- The `/abcd:build` command page lists all four refusals the pick commit's worktree stage can raise, each with its cause and what to do: a missing git identity, the intent no longer planned in the lane's worktree, a lane branch whose first commit is not the pick's, and a worktree dirty with other changes. (iss-2610120926008447)
- An unknown flag no longer blames a stale binary when the binary is not stale. A dev build run from a source checkout through `go run` is told that the plugin surface documents the flag and this build lacks it, with no `abcd update` advice; only a release-stamped copy still gets that advice. The note also matches only a fenced synopsis line that invokes exactly the command typed, so a flag mentioned in prose or under another sub-verb gets the plain unknown-flag refusal. (iss-2610120921425348, iss-2610120921497084)

## [0.14.1] - 2026-10-14

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

### Fixed

- **`abcd guard` judges a command behind an append or subscript assignment.** `NAME+=`, `NAME[SUB]=` and `NAME[SUB]+=` are read as assignment prefixes wherever `NAME=` is, as bash and zsh read them, so `FOO+=x rm -rf /` is judged as the `rm` it runs and blocks, while ordinary lines such as `FOO+=x echo hi` stay allowed. (iss-2610121214249290)
- **abcd's home folder is your account's alone.** Before any command runs, abcd narrows an existing home folder it owns that other accounts could list or read to the owner only, and does the same for each lane worktree it adds; it never follows a symlink and never changes a folder another account owns. New home and store folders were already created owner-only. (iss-2610120949163534)
- **`abcd update` and `abcd ahoy install` verify a release binary's signed build provenance, not only the release page's checksums.** Before swapping or promoting a binary, abcd checks the release's SLSA provenance in process, held to abcd's own release workflow, so a binary and checksum list replaced together on the release page is refused; any failure, offline included, refuses and names the by-hand install. On a cold cache, `ahoy install` adopts an existing PATH copy only after the same check on the copy's own bytes, and a copy that fails or cannot be checked ends the run partial with the `gh attestation verify` command for that file. (iss-2609231050273096, iss-2610120617515834, iss-2610120955431790)
- **The plugin's first-run bootstrap and the site's install script verify the download with `gh attestation verify` when `gh` is available.** A failed verification refuses the install; with `gh` absent, too old for the command or not signed in, they install on the checksum alone with a warning naming why and the check to run by hand. The install one-liners in the README and the install guide carry the same step. (iss-2610120617521209)
- **A cached abcd release older than the newest one this machine has installed is refused.** The bootstrap, `abcd update` and the site's install script record a newest-release mark in abcd's home folder, the cache attestation names the release it vouches for, and `ahoy install` and the bootstrap refuse a cached release older than the mark; a withdrawn release is refused naming `abcd update <tag>`, the one way to lower the mark. A failed attestation write removes the old attestation instead of leaving it in place. (iss-2609151847117977, iss-2610120601505029)
- **The site's install script ends by reporting the installed version** through `abcd --version`, instead of an error from a `version` command abcd does not have. (iss-2610120704269048)
- **abcd reads its settings from a group-writable home folder only when that group is its owner's alone.** A folder its group can write is refused unless the group's only member is the owner, and refused whenever the members cannot be read, as on macOS or where accounts come from a network directory service. The refusal names the repair: `chmod g-w`, or `chmod go-w` when every account can write it. (iss-2609290703091174)
- **The status line's trust check judges every link in a chain.** Each hop of the recorded entry's link chain is judged where it sits, so a link inside the working tree, in a directory its group or other accounts can write, or in another account's directory is refused, as is a chain of more than four links. (iss-2610050844241683)
- **A rule from a user or repository override cannot render as a heading.** Each override rule body is rendered inside a code fence under its bullet, longer than any fence in the body, so no markdown in it renders for a reader that shows the injected rules as markdown; bundled rules keep their markdown. (iss-2609020219265817)
- **The release cut refuses another account's home path in the changelog or the release page**, naming the kind and the line but never the path; usernames stay allowed. (iss-2609290405451613)
- **A release scan exclusion that matches no file is named.** The dry run, the ship report and the cut's precheck warn on every declared exclusion fragment that matched nothing, so a typo or a fragment left behind by a rename is seen, and refuse under `strict_warnings`. (iss-2610120929469571)
- **`abcd guard` follows a value the same line assigns and then uses.** A pid list a search printed into a variable or a file and then killed, a pid list a `grep` or `awk` filter takes from a `ps` listing, a stream path in a variable a shell reads, text a variable holds that a string runs, and `pkill` or `killall` named through a variable are each judged as what they carry. A variable the line did not set reads as before, so `kill "$pid"`, `ps -o pid= -p N | xargs kill`, a recorded pid file and `"$GO" build` stay allowed. (iss-2609281134544802, iss-2610112214257996, iss-2610120916220240)
- **`abcd guard` refuses a script a line downloads or writes and then runs.** A file saved from `curl` or `wget` and then run, sourced or fed to a shell on the same line is refused as reading a stream, and a `source` or `.` of a file the line writes is refused even when that file does not exist yet. (iss-2610120916248850, iss-2610120953449511)
- **`abcd guard` reads a script found through an extended `PATH`.** After `PATH=dir:$PATH`, `export PATH="dir:$PATH"` or `PATH+=:dir`, the search walks the value entry by entry, so a sourced file in `dir` is judged; `export PATH="$HOME/bin:$PATH"` on its own stays allowed. (iss-2610120953445472)
- **`abcd guard` reads the file zsh would run.** zsh's `path` array is read as `PATH`, a zsh `source` of a bare name looks in the working directory first, and where the shell is not known both readings are judged; a variable the line sets without `export` is read as handed down to a child shell unless the line takes the export away. (iss-2610111730513071, iss-2610111730551327, iss-2610111730574385)
- **`abcd guard` follows `cd` and `pushd` into the directory the shell enters.** A bare `pushd` swaps to the directory the line's own `pushd` left, and leaves the directory unknown, never home, where the line did not set the stack; bash's `cd a b c` enters `a`; and zsh's `cd -x` enters a directory named `-x` where one exists. The scripts that follow are read there. (iss-2610111815024967, iss-2610111855583968, iss-2610111855592575)
- **`abcd guard` allows two everyday lines it blocked.** After `unset CDPATH`, a `cd name` is read with no `CDPATH` search, and zsh's `fpath=(dir $fpath); autoload -Uz compinit` and `fpath+=(dir)` idioms read `$fpath` as the account's own directories; a fixed directory holding a hazard still blocks. (iss-2610111730597708, iss-2610111749099986)
- **The implement loop keeps a repository's own git settings wherever your own git would.** Lane worktrees and restarts read your global and system git config, so a Git LFS repository's lanes hold the real files rather than pointer text; the pick commit and the sync merge run the repository's hooks, commit signing and merge drivers; a lane's checkout runs its post-checkout hook under its own sixty-minute bound, and a restart's reset runs its hooks. A sync the repository refuses before merging is refused with git's reason. (iss-2610111729375108, iss-2610111729399920, iss-2610120640452939)
- **A lane branch another checkout stands on is protected on a case-folding filesystem.** Landing or discarding a lane compares branch names without regard to case where the filesystem folds case, as macOS does by default, so a run naming `build/Lane-1` refuses to delete `build/lane-1` from under a worktree that has it checked out. (iss-2610121209284195)
- **`abcd build` and `abcd drain` start on time even when a runner's quota report ignores its deadline.** The start's quota query returns at the caller's deadline whatever the runner does. (iss-2610121204263271)
- **The planning interview's change guard pins each submodule's git pointers before git runs.** A changed `commondir` in a submodule's git directory, a rewritten `.git` pointer in a submodule's path, and the pointer of a submodule added since the first reading are each refused before git reads through them. (iss-2610050504094430)
- **abcd refuses a hand-edited run file that carries hidden characters.** A series, run state, drain state or lane receipt whose stored pace settings, hand-back or judgement text, receipt model or resolution text holds a control, bidirectional or zero-width character is refused when read, without echoing the value, so none reaches the `--json` output of `build next`, `drain`, `implement record` or `implement status`. (iss-2610120925598775, iss-2610121206163414, iss-2610121505153157, iss-2610121516559163, iss-2610121532247004)
- **Repository and tool text on abcd's `--json` output is masked.** Control, bidirectional and zero-width characters are masked in a run's state where it is stored and where it is read, in spec step titles and the pull-request titles built from them, in the run log's outage spans and every `implement report` field, in a runner's reported model, in issue-record validation errors, and in the reasons, titles and records `drain`, `capture list` and `capture status` show; the records themselves are left as written. (iss-2610121542240257, iss-2610121542385455, iss-2610121542268630, iss-2610121542263820, iss-2610121653432051, iss-2610121516552317, iss-2610121542258412, iss-2610121542258778, iss-2610121653499543)
- **abcd's terminal-safe mask covers more invisible characters.** Unicode tag characters, the interlinear annotation marks, the Mongolian vowel separator and the combining grapheme joiner are masked wherever abcd masks text, and refused wherever it refuses hidden characters. (iss-2610121602237516)
- **record-lint's agent-contract check closes two ways around a prompt version bump.** A prompt under `agents/` that is a symlink, or an `agents` directory that is or lies under one, is reported naming the path; and only a higher `prompt_version` counts as a bump, so moving a prompt back to an older version is reported naming both. (iss-2610111724587800, iss-2610111737295671)
- **`abcd implement load --wait` holds across every account on the machine.** It reads the process table and stays shut while any account's `make preflight`, an earlier waiter or a race test run is live, then waits a random 15 to 60 seconds and checks again before opening; no file is shared between accounts. abcd's own `make preflight` runs its test stages behind this gate, with test parallelism sized to the cores and the current load. (iss-2610140638074587, iss-2610102020442624)

## [0.14.0] - 2026-10-12

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

### Added

- **The `/abcd:` menu lists the commands people use.** Commands only agents run, such as the guard that judges a shell command, are hidden from the menu and keep their names; typed in full, the host says to ask the agent, which still runs them. The menu holds 15 commands where it held 35, `abcd --help` lists the same commands for a person, and `abcd --help --agent` lists every verb with the page an agent reads next. (itd-2610090831227812)
- **Breaking: seven commands are merged or retired, with no alias.** `abcd source` and `abcd memory`, with the `/abcd:source`, `/abcd:memory`, `/abcd:consult` and `/abcd:ingest` pages, merge into `abcd library` (`init`, `add`, `declassify`, `ledger`, `sync-banlist`, `cite-check`, `ingest`, `ask` and `lint`), whose `add` asks a source's class at a terminal when none is given; `abcd changelog` is gone, and `abcd launch --dry-run` previews the release cut instead; `/abcd:prepare-this-repo` folds into `/abcd:ahoy install`; and the `/abcd:version` page retires, while the board shows the installed version and `abcd --version` still answers. A script or habit that calls an old name stops working: call the new one. (iss-2610090831317531)
- **`abcd build next` picks the readiest planned intent itself, and writes down why.** It considers every planned intent that passes every check `abcd build <itd-N>` runs, scores each on its own record (how clear its acceptance criteria are, whether its spec names the tests, how few packages it touches), takes the readiest, oldest among equals, and commits onto that intent a grounds entry naming every candidate, why each lost and what would show the pick wrong, as the lane's first commit. It makes one pick per run; `--max <n>` or `--until-empty` keeps it going. A spec gains a `## Footprint` section the score reads. (itd-2609211116005482)
- **A spec lists its steps, and `abcd build` lands them one at a time.** A spec's `## Steps` section, seeded empty by `abcd intent plan`, is built as one lane and one pull request per step, in order, and a step runs beside earlier ones only when its plan says so; a spec with no steps is one step. A step that does not fit the cut leaves the unfinished steps in the remainder spec `spec close --remainder` mints. (itd-2609212103565953)
- **An autonomous run keeps a pace it was never told.** A run started with `abcd build` or `abcd drain` follows a working window, a pause after it and a ceiling on lanes and validators alive at once, layered flag over repository over machine over the bundled default of 120 minutes of work, no pause and two lanes, and the run record names the layer that applied. `--pace <work-minutes>/<pause-minutes>` and `--sub-agents <n>` set them for one run. A pause is a time written into the run's state file, and an invocation before it refuses, naming it. Where a runner reports its remaining quota, a run whose estimate exceeds it refuses to start; a rate-limit response checkpoints the lane and ends the window early. (itd-2609201925079472, iss-2610100546338578)
- **Setup asks whether abcd keeps parts of the README current, and which.** `abcd ahoy install` asks the owner, and on a yes offers the parts it can read from the project itself, each in its own marked place: a line naming the licence, links to files such as the changelog, contributing guide and security policy, a table of contents and, for a project declared public, the forge's live release and build badges, with a managed-with-abcd badge off unless turned on. `--readme-parts <list>|none` answers without the questions. Each setup run rewrites the chosen parts; abcd never writes the title or the owner's own words, reports and leaves a part edited by hand, and creates a README holding only the chosen parts where none exists. (itd-2610031348087517)
- **`abcd implement load --wait -- <command>` waits for capacity before it runs a command.** One waiter judges race runs by their arguments with its own ancestry excluded, waits for the machine's load to fall below a per-machine limit, and admits one waiter at a time through a machine-wide hold. It exits with the command's code, or 128 plus the signal number when a signal killed the command (143 for SIGTERM). The LOAD rule domain teaches it in place of hand-written wait loops. (iss-2610111826193257, iss-2610120157489609)
- **An implement run stops when the repository's git settings change under it.** The run's first check records a fingerprint of every repository-level git setting that can name a program (filters, hooks, diff and merge drivers, signing programs and remote addresses among them), the hooks directory and each lane worktree's own settings. Every later step, discard, restart and rate-limit checkpoint compares it first and stops, naming the changed keys and files but never a value, so a filter planted in a lane never runs. `abcd implement step --accept-config-change` records the settings as they stand once a person has looked. (iss-2610111600058575)
- **Staged transcripts of a repository that no longer exists can be discarded.** The session-start report gives such a pile its own line naming the repository, its root commit and its size, with the commands to list and discard it; `abcd history staged` and `abcd history discard` take `--root-sha` and reach the user-level store with no checkout, and `staged --all-repos` marks the row ORPHANED. Discarding keeps its per-file `--yes`, and nothing is deleted automatically. (iss-2609091717146700)

### Fixed

- **`abcd guard` refuses an `rm` whose operand starts with a variable that can be empty, followed by `/`.** `rm -f "$VAR"/*` is refused with `"${VAR:?}"/...` or a literal path as the form to run instead, and the SHELL rule domain teaches it. Inside a double-quoted `sh -c` string the guarded form is allowed, while an alternative or an escaped default that expands to nothing there is refused; a guard nested in a default is read, and arithmetic expansion stays allowed. (iss-2610091942156774, iss-2610100938485695, iss-2610110025455728)
- **`abcd guard` reads the script the shell actually runs.** A `..` in a script path resolves physically, as the kernel does, and `cd -P` records the physical directory; a `source` command's own `PATH` prefix is the path its search reads; and a `cd` that searches `CDPATH` enters the one directory holding its operand when exactly one exists, and otherwise refuses, its reason saying whether the line set `CDPATH` or the environment exported it. (iss-2610111600031244, iss-2610111749083184)
- **`abcd guard` follows a `cd` the way both bash and zsh read it.** zsh's `-q` and `-s` and `pushd -n` are read as options, and where the two shells read a `cd` or `pushd` differently (a second operand, or an option word one or neither shell takes), the scripts after it are read in every directory either reading enters, and a hazard in any of them blocks. (iss-2610111749093946, iss-2610111809142536, iss-2610111851225403)
- **`abcd guard` reads two ways zsh runs code from a file.** A process substitution spelled `=(...)` is read as a stream, as `<(...)` is, so sourcing or running one is refused; and `autoload`, `functions -u` and `typeset -fu` are read as loading a function file, found through the `FPATH` or `fpath` the line sets and judged, with a name, option or directory the line does not fix refused as an unread script. (iss-2610111559070779, iss-2610111600022820)
- **`abcd guard` refuses a `BASH_ENV` or `ENV` value the shell would expand.** A value holding a dollar sign or a backquote is refused as an unread script, both where a shell is handed it and where a script run directly reads `BASH_ENV`, because the shell expands the value before it opens the file. (iss-2610111600039059)
- **An abcd question is judged on its own label.** The question check sets whose answer is awaited from the question's chip (Product for the product thinker, Tech and Setup for the facilitator) and never refuses a labelled question on the mode, which returns to managed when the answer comes back. A refusal for another fault lists only the parts that refuse it, with a rows overrun noted as never refusing on its own; and when git will not name the repository root, the check says so on stderr and exits 1 instead of letting the question through without a word. (iss-2610100626211810, iss-2610100626327722, iss-2610110432159652)
- **READY means the build will start.** `abcd intent ready`, the closing verdict of `abcd intent interview`, `abcd itd-N` and the `abcd spc-N` page run the build's open-questions check, so an intent whose `## Open Questions` still lists an unanswered item reads NOT READY, and its next move names the questions and the planning interview instead of saying to implement. (iss-2610101610446956, iss-2610111759340919, iss-2610111759346608, iss-2610112214150230)
- **The implement loop no longer waits in silence on a pull request that cannot merge.** The land stage reads the pull request's mergeability from the forge and refuses a conflicting one, naming the files a driver-free merge conflicts in and the merge drivers the forge ignores, with a hand merge as the remedy. Each drain move finishes landing every lane whose pushed head is on the default branch, removing its worktree and branch. (iss-2610110908443341, iss-2610090936460789)
- **Restarting or discarding a lane touches only that lane.** `abcd implement step --discard` and a hand-back's discard refuse, before removing anything, when another checkout has the lane's branch checked out, naming it. A restart and a rate-limit checkpoint copy aside only a receipt file inside the lane's own directory and refuse anything else with nothing changed; a checkpoint whose save-aside is refused marks the await, so `abcd implement step --restart <lane>` re-tells it, a validator's included; and a checkpoint leaves alone an await a restart has already re-told. (iss-2610120137339391, iss-2610120527586962, iss-2610100913086397, iss-2610100913088696)
- **`abcd build` and `abcd drain` cannot hang on the start's quota query.** It runs under a two-minute deadline, and its error reaches the budget row and the run record with the home directory redacted. (iss-2610100913096412)
- **The implement loop's sync merge works on git older than 2.44.** Its built-in merge passes the histogram diff and its labels only on git 2.44 or later, so a merge on Apple Git 2.39.5 no longer fails on an option it does not know, and still no repository merge driver starts. (iss-2610111549593667)
- **The implement loop's refusal of a base without AGENTS.md names `/abcd:ahoy install`**, which sets one up, instead of a command that does not exist. (iss-2610101707453618)
- **The status board's Now list titles a run started for an issue.** Its rows carry the issue's one-line summary prefixed `issue:`, and a lane leaves the list once its branch is gone or has landed on the default branch. (iss-2610090824041378)
- **A record's file name stays within the Windows path limit.** Every minted slug is cut at 40 characters, and every record minted before the cap is renamed to it, with ids unchanged and every link rewritten; the release cut keys a record on its id within its folder, so a renamed record is neither added nor removed. (iss-2610100626320367, iss-2610121215586434)
- **Surprise, admission, disposition and reframe records draw a new id on a clash.** A minted id that lands on an existing record is drawn again, as issue ids are, instead of refusing the write when two records are minted in the same second. (iss-2610092011131598, iss-2610110359273529)
- **A cold reading's excluded sections cannot travel under a variant heading.** A heading differing only in case is redacted, and headings match only when they render alike; a heading inside an HTML block, or one spelled with a lookalike character such as a Cyrillic letter, is refused rather than passed into the bundle. (iss-2610101819067941, iss-2610101930219027, iss-2610101930329211, iss-2610101930333607)
- **A principle link with parentheses in its address is read whole.** Principle statement links unwrap through the shared CommonMark link scanner, so an address such as `Audit_(finance)`, an escaped parenthesis, an angle-bracket address or a title no longer leaves a fragment in the reading bundle. (iss-2610110348151970)
- **The README contents part links the anchors the forge renders.** Anchors are built from a heading's rendered text, with character references decoded and inline HTML dropped; a heading inside an open HTML block is not listed; code spans are read once; and a heading with an emoji shortcode, with any later heading whose anchor it could shift, is listed without a link and named in a note. A README the parts would grow past setup's 1 MiB cap is refused, naming the cap, and left unchanged. (iss-2610111850237083, iss-2610111850405447, iss-2610111851312171, iss-2610112237411831, iss-2610111552464704)
- **A broken documentation check no longer passes in silence.** Bare `abcd lint` raises a target's refusal as an error finding and exits 2, so a docs-lint root naming a retired file fails instead of being skipped; `abcd ahoy` reports each missing root as the gap `docs_lint.root_missing`; and `ahoy install` seeds `.abcd/docs-lint.json` with `docs` and `README.md` only where they exist. (iss-2610100649479892, iss-2610040758095861)
- **The hooks advice no longer shadows a global hooks dispatcher.** The pre-commit and prepare-commit-msg hooks `ahoy install` scaffolds, abcd's contributing guide and its commit-msg hook give the three-way `core.hooksPath` advice: set it when unarmed, have a foreign dispatcher call `.githooks/`, and do nothing when armed. (iss-2610101903385281, iss-2610111820465940, iss-2610112148115897)
- **The `.gitignore` block `ahoy install` writes has a plain ASCII comment line**, so a repository whose writing rules ban non-ASCII no longer fails on a line it cannot edit; a block carrying the old comment still reads as no drift. (iss-2610020704163406)
- **abcd refuses a home directory inside a working tree as its machine layer.** A `$HOME` at or below a checkout is not read as the machine's abcd configuration or credential home unless it is the account's own home, as the account database names it and never as the environment says; the machine layer then reads as absent, with a note naming the refusal. (iss-2609300012273350)
- **The macOS keychain home refuses a value too long for the `security` tool before writing it.** Measured on a Mac, the longest value that round-trips is 2001 bytes; a longer one is refused naming the limit and pointing at the abcd home, where it used to fail with nothing stored. (iss-2609281654467661)
- **A refused release cut names its uncommitted open records.** An issue record under `open/` that differs from HEAD gets a refusal entry of its own beside any unfixed or deleted finding, the findings line counts them, and `commands/launch.md` and the brief say the unfixed-finding refusal covers them. (iss-2610072347238476, iss-2610090642371836)
- **`exclude_path_fragments` matches whole path segments.** A fragment's segments must appear in order in the path, a fragment ending in `/` names a directory, a dot-led fragment with no slash also matches the end of a file name, and a single-character fragment is a configuration fault that makes the scanner unavailable, so the launch refuses rather than drop files from its scan. (iss-2610111600051340)
- **record-lint's agent-contract check compares the `prompt_version` itself.** It reads the frontmatter value on both sides of the range, so an instruction edit under `agents/` no longer passes on an added body line or a trailing space. (iss-2610111600065621)
- **The disembark probe grounds the invariants, naming and personas sections in their own brief files**, as it does open questions and trade-offs, and the pack's per-section file prints a partial section's reason as `Why partial:`. (iss-2610072347247487)
- **A git lookup with no deadline waits for git's answer on a loaded machine.** The site build's root lookup and the root-commit lookup no longer fail when git's output is slow to arrive; under a deadline a miss is retried once and then reported as a timeout, never as no root commit. (iss-2610100846469473)
- **Stopping the dashboard tells a gone server from a slow read.** On Linux a process that exits during the read counts as gone; on macOS a `ps` killed by its own timeout is an error, so stopping no longer takes a live server for stale and forgets it. (iss-2610112201576037, iss-2610112255507078)
- **The issue-resolution gate names a near-miss declaration.** A `Refs:` or `Resolves:` line naming an issue beside an intent, ADR or spec id is refused with its fix: put the issue ids on a line of their own. (iss-2610090849280432)
- **abcd's own CI no longer stalls its merge queue.** The macOS suite runs once per change, in the queue and in one race-enabled pass, and reports from an ubuntu runner on a pull request; CI no longer reruns on a push to `main` and checks the default branch nightly; superseded merge-queue runs are cancelled; and the queue's check timeout is 90 minutes. (iss-2610110613372021, iss-2610110938282654, iss-2610110938293273, iss-2610110938294826, iss-2610110941289527)
- abcd's tests create their bare repositories with git's background maintenance off, so a test's cleanup no longer fails on a directory git is still writing. (iss-2610112202081803)

## [0.13.4] - 2026-10-10

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

### Added

- **Autonomous runs wait out a lost connection.** When the network or the model service drops during an `abcd implement` run, lanes carry on with offline work and wait at the steps that need the lost service on one probe shared by the machine and recorded in the run state, retried at 1, 5 and 10 minutes and then hourly for up to 8 hours, each probe testing only what failed. If the service has not returned by then, the run stops every step, reports what was done and what is left, and notifies once. A usage or rate limit is reported as it is and never waited out as an outage. `abcd implement step --restart <lane-id>` saves a dead or yielded lane's uncommitted edits aside for review and restarts it from its last commit. (iss-2610080620372731)

### Fixed

- **`abcd guard` reads a script a shell will run before it judges the command.** A script operand, a `source` operand, a startup file named by `BASH_ENV`, `ENV`, `--rcfile` or `--init-file`, the startup files a shell reads under an assigned `HOME` or `ZDOTDIR`, and a file redirected into a shell's standard input are now read and judged against the registry like the command itself. A script written earlier on the same line is refused, a startup file given as a process substitution is refused as a stream, and the stream refusal no longer suggests running an unread file instead. (iss-2610090821484829, iss-2610090821489740, iss-2610090932257904)
- **`abcd guard` judges the commands bash takes from its environment.** Command substitutions in a `PS0`, `PS1`, `PS2` or `PS4` value and a `PROMPT_COMMAND` value are judged wherever the line assigns them, and the body of a function exported to bash through `env` or `sudo` is judged with the inline rules. `env` and `sudo` now treat every `NAME=value` operand before the command as an assignment, as they apply it. (iss-2610090925390900, iss-2610090925399967)
- **`abcd guard` judges the command string given to `trap`.** A `trap` action, and the callback of `mapfile` or `readarray -C`, is read the way `eval`'s arguments are, so a blocked command there now blocks. The reset and list forms, such as `trap - EXIT`, carry no command and stay allowed. (iss-2610090821476887)
- **`abcd guard` judges the body of a `function name { ... }` definition.** A blocked command inside a function written with the `function` keyword now blocks, as it already did in the `name() { ... }` form, where it used to only warn and so ran. zsh's `repeat COUNT` is stepped over the same way. (iss-2610090821313095)
- **The secret scanner counts a file as text only when the whole file is text.** It used to decide from the first 8 KiB. A file with a NUL byte or invalid UTF-8 anywhere is now Unscanned with its reason, so the launch gate refuses it instead of counting it as scanned. (iss-2610090821502084)
- **The secret scanner decodes a JSON escape stacked on a percent encoding.** Each decoder now also runs over the other's output, in both orders, with every hit mapped back to the raw line, so a token or home path encoded both ways is found, refused by the launch gate and redacted. (iss-2610090821491948)
- **The secret scanner scans the bytes a compressed PNG chunk carries after its zlib stream.** In zTXt, iTXt, iCCP and IDAT chunks that tail is now decoded and scanned, where the image used to count as fully decoded with it unread. (iss-2610090821499579)
- **The secret scanner scans the whole of a tar archive's extension headers.** A GNU long-name or long-link body is covered past its first NUL, a PAX header body is covered whole, and each body's padding must be zero, where the archive used to count as fully decoded with part of those bodies unread. (iss-2610090821512707)
- **A skip fragment no longer exempts files from the launch scan without saying so.** A file that `skip_path_fragments` in `.abcd/config/pii.json` alone sends to byte-only scanning is now Unscanned with its reason, so the launch refuses and names it, unless its extension or name is on the reviewed skip lists. A cut that relied on such a fragment refuses until the path is excluded on purpose: the new `exclude_path_fragments` field takes a fragment with a required reason, and those files are reported as excluded by choice and never counted as scanned. (iss-2610090821506490)
- **abcd's git reads fetch nothing missing from a partial clone.** abcd sets `GIT_NO_LAZY_FETCH=1`, so on git 2.44 or later reading a missing object is an error and starts no configured transport. Git older than 2.44 ignores that variable (Apple's Command Line Tools ship 2.39), so there abcd refuses, before git starts and naming the 2.44 floor, every object-reading git command in a repository that declares a partial clone or a promisor remote, `check-ignore`, `config --blob` and most `ls-files` forms included. A repository with no promisor remote reads as before. (iss-2610090821527948, iss-2610091935324732)
- **The launch dirty check runs no content filter the repository names.** It blanks every clean, smudge and process filter before its diff against HEAD, so a checkout's filter program neither runs nor decides what reads as clean, and a required filter fails the check closed. abcd's filter-free working-tree reads (status, the launch and intent-consistency dirty checks, the release-receipts status) also pass `--ignore-submodules=dirty`, so no filter a submodule's own config names runs; a moved submodule pointer still reads as a change. (iss-2610090821548169, iss-2610091935327982)
- **Read-only `git log` and `git show` calls start no signing program.** Every git command abcd runs in isolation pins `log.showSignature=false`, so reading a signed commit during a probe such as `abcd disembark probe`, the site history or the decisions-append check no longer starts the repository's `gpg.program`. (iss-2610090821531394)
- **record-lint's agent-contract bump check runs no diff program the repository names.** Its diffs pass `--no-ext-diff` and `--no-textconv` and blank the repository's content filters first, so no `diff.external`, diff driver command, textconv or clean filter runs or writes the text the check reads for a `prompt_version` bump. (iss-2610090821531570)
- **A patch diff abcd runs starts no diff inside a submodule.** Every git command abcd runs in isolation pins `diff.submodule=short`, so record-lint's decisions-append and agent-contract diffs show a moved submodule as its pointer change and no submodule's own `diff.external` or textconv runs. (iss-2610091935325886)
- **The implement loop's pick commit and sync merge start no signing program, automatic gc or maintenance.** They run with `commit.gpgsign=false`, `gc.auto=0`, `maintenance.auto=false` and `GIT_NO_LAZY_FETCH=1`, so no `gpg.program`, `gpg.ssh.program` or `gpg.ssh.defaultKeyCommand` starts and a merge in a partial clone fetches nothing; the commit is still made and content filters still run. (iss-2610090821520843, iss-2610091935334207)
- **The implement loop's lane sync merge runs no merge program the repository names.** Every configured merge driver, and `merge.default`, is replaced with git's built-in text merge for that merge, so the result is git's own. (iss-2610090821510097)
- **The implement loop refuses a worktree path it did not derive.** The land, implement and validate stages and both worktree discards now check the run state's worktree path as the brief stage does, and refuse before anything is created, run or removed at a path the loop did not derive. (iss-2610090821552801)
- **abcd refuses a repository root that `core.worktree` points above the checkout.** A root is accepted only when its `.git` is the git directory git found, or a gitfile naming it, so `abcd decide`, intent, spec, capture and memory writes can no longer land in an ancestor directory. (iss-2610090821543020)
- **`abcd ahoy` reports an ignored `~/.abcd.noindex/filter-roots` file.** A filter-roots file that fails its ownership, mode or symlink checks is still ignored, but `abcd ahoy` now reports it from any folder as the machine-scope gap `filter_roots.ignored`, naming the check it failed, so content filters no longer switch off for a listed checkout with no notice. (iss-2610091920437492)
- **`abcd dashboard start` starts when one Tailscale address cannot be reached.** Start now drops a Tailscale address its self-check cannot connect to, naming it and the reason in the start line and `--json`, and serves on the addresses that answered; it refuses only when none does. On a Mac whose Tailscale could not reach its own IPv6 address, the dashboard used to stop and could not be opened from any device. (iss-2610090841317423)
- **abcd is built with Go 1.26.9.** The toolchain moves from Go 1.26.7, picking up the standard library's fixes for vulnerabilities in packages abcd reaches, among them `net/http` and the `html/template` that renders the dashboard page; `govulncheck` reports no reachable vulnerability. (iss-2610090821550872)
- **The launch, prepare-this-repo and implement docs match the code.** `commands/launch.md` and the `--allow-dirty` help name the findings gate's refusal of records still in `open/` (and the help, the cut's refusal of uncommitted records); prepare-this-repo sets the hooks path only when it is unarmed and names `.abcd/record-lint.json`; the `implement step --discard` help lists its steps in the order the code runs them. (iss-2610081312364884)

## [0.13.3] - 2026-10-08

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

### Added

- **`abcd intent edge` links one intent to another.** `abcd intent edge <itd-N>` adds and removes an intent's `blocked_by` and `builds_on` edges with `--blocked-by`, `--unblock`, `--builds-on` and `--drop-builds-on`, as `capture link` does for issues, so the build gate's blocked check no longer depends on hand-typed edges. It refuses an id no intent store holds, an edge from an intent to itself, and removing an edge that is not there, and writes nothing when it refuses. (iss-2610040758579292)
- **A question that is only too long is shown, with a note to the agent.** When the question guard's only finding is the rows limit, the question now reaches the person and the agent is told which tabs ran over and by how much. A new `abcd:question-drafter` agent drafts abcd's questions so they fit, counting rows as the check does. The guard hook also refuses through the host's JSON deny, so a refused command no longer echoes the hook's command line before the guard's message. (iss-2610072113549994)

### Fixed

- **`abcd ahoy install` shows what each approval will write.** Each category approval now lists the changes it would apply, asks in plain words, and its yes option says how many changes it writes. Before this, each approval was a single line such as "Apply conventions-file changes?" whose yes option pointed at text above that did not exist. The question check now refuses any question whose yes option points at text above when no such text is given. (iss-2610071528375981)
- **A refused `abcd ahoy install` exits 2.** The install refuses on a symlinked `.abcd`, a stale binary or the retired `docs.target` value. In each case it still prints its result, then exits 2 where it used to exit 0, so a script can tell an install that wrote nothing from one that landed. `abcd ahoy remote apply` now exits 2 on a refusal too, where it used to exit 1, and an aborted apply still exits 1. A script that read a refused apply as exit 1 needs updating. (iss-2610031915386832, iss-2610020705158672)
- **`abcd ahoy` creates the committed tiers `abcd lint` requires.** An install that reported no gaps could leave out the shared working tier, so the newly adopted repository then failed `abcd lint` on `three-tier-layout`. `ahoy` now reads the same list of required tiers as the lint, detects a missing one and creates it, and seeds `.abcd/work/DECISIONS.md` with a header. (iss-2610071538028804)
- **A value flag on `abcd ahoy install` asks before it changes a saved setting.** A flag such as `--docs-target` that would change a saved setting now asks the config-change approval even when detection found no config gap. A decline drops the flag, saves nothing and names the flag; `--yes` or `approve.config-change` applies it. Before this, the setting was saved and `AGENTS.md` re-rendered even though every approval the run asked was declined. (iss-2610071538032843)
- **Banlist health reads the hooks path that git actually uses.** When a clone has no local `core.hooksPath`, banlist health now reads the global or system value, as git does, and reports the hooks path as armed, unarmed or foreign. A global dispatcher that chains to `.githooks/` is no longer reported as unarmed, and the status no longer tells you to arm the clone with a local override. (iss-2610020704152920)
- **`abcd lab` works in a repository that is not abcd.** In any other repository, `abcd lab preflight` reports the dual-binary group as not applicable and says why. Before this, every lab outside abcd halted at its first step, because the check required a `bin/abcd` that only abcd's own source can build. `abcd lab mint` also no longer tells such a repository to build `bin/abcd`. (iss-2610071538011774)
- **The bundled ROADMAP rules no longer teach phases and milestones.** A prompt about a roadmap, milestone or phase used to inject "each phase ends in a milestone" into managed repositories. It now injects the current statement: phases and milestones are retired, work is sequenced by dependencies and shelves, and the checkpoint is the derived release. (iss-2610030807157970)
- **The bundled INTENTS rules no longer limit personas to Alice, Bob and Carol.** The rule now teaches an open alphabetical sequence (Alice, Bob, Carol, Dave, and on) that a repository extends. It points at the repository's own persona roster for each persona's name and role, so adding a fourth persona no longer means overriding the whole rule. (iss-2610040758394205)
- **Ordinary prose that says "kill" no longer loads the SHELL rules.** A guard entry can now mark its command as an everyday verb, and such a command loads SHELL only with the flag or operand shape its pattern declares. A prompt such as "kill the feature flag" no longer injects the SHELL block, while `kill $(pgrep ...)` and `... | xargs kill` still do. (iss-2609300123431381)
- **The question guard's rows limit says what it counts.** When a question runs over the limit, the guard now reports the whole tab's rows, split into header and frame, question text, and options. The GRILL rule now says the twenty-four rows include the header, the host's frame, the question text, and every option's label and description, not the question text alone. (iss-2610071538055431)
- **The doc-fidelity coverage check runs even when no intent ships.** A release cut that ships only issue fixes, and a `spec close --remainder`, now refuse a verb, sub-verb or agent that no brief chapter names. Before this, both skipped the whole gate. A saved docs review is still required only where an intent ships. (iss-2610020728118137)
- **The release cut's findings gate sees uncommitted captures.** `launch ship` now refuses a working tree whose open issue records differ from HEAD, names every path, and offers no `--allow-dirty` waiver. Before this, a major or critical finding that had been captured but not committed was invisible to the gate. (iss-2610050927169919)
- **The OpenAI-compatible provider refuses a request too large for the model before sending it, where the server says how large that is.** Before each chat call, the adapter reads the service's model list. If the list gives the model's served size (vLLM's `max_model_len`), the adapter asks the same server's `/tokenize` for an exact count, and refuses only when that count plus `max_tokens` is over the size. The refusal names both numbers, where each came from, and a listed model that fits. Without both figures, the request is sent as before and the server's own refusal text is kept. The model-list read now happens on every call, with every provider. llama.cpp, LM Studio and Ollama publish their served size elsewhere and are not checked. (iss-2610030956156354)
- **The disembark probe reads the authored open-questions and tradeoffs brief files.** The open-questions and tradeoffs sections now also count as grounded from the repository's own `03-open-questions.md` and `04-tradeoffs.md`, and a stub counts as partial. Every partial verdict at every tier now gives its reason, shown as `why partial:`: what was found and what would ground it. (iss-2610040758387938)
- **`abcd report` accepts a plugin slash command in a field.** A field naming a command such as `/abcd:report` is no longer refused as a filesystem path; a real path still is. (iss-2610071538064699)
- **The `ahoy` page names both stray-hook gap ids.** A second abcd hook on the same event is reported as `harness.stray_hook.<Event>.<n>`, numbered from 2. `commands/ahoy.md` now says so, alongside `harness.stray_hook.<Event>`. (iss-2610051540383966)

## [0.13.2] - 2026-10-07

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

### Fixed

- **A guard refusal reads as one short line.** Each hook's shell now lives in its own script under `hooks/`, and `hooks.json` runs it with a one-line command under fifty characters. When a hook refuses a call, the host's hook-error line now shows a short path followed by the hook's own message. Before this, it showed several thousand characters of inline shell, wrapped and cut at the terminal width, with the guard's message buried at the end. (iss-2610041345196368)
- **The interview's change guard can no longer be pointed at another git directory.** In a plain-Terminal interview, the guard's first reading of a run pins git's own directory and common directory, along with the two files that place them: a linked worktree's `.git` file and the git directory's `commondir`. If the interview's role rewrites either file during a turn, the guard names it as that turn's change and does not follow it. A reading in which git names directories other than the pinned ones is refused. (iss-2610050348402910)
- **A large file written into the working tree no longer holds an interview turn while it is hashed.** One reading of the change guard now hashes at most 2 GiB of what it owns. The paths git lists are sized before any of them is hashed, and a listing over the bound is refused with its largest path named. Git's own directory is counted as it is reached, and no file is hashed past its recorded size. (iss-2610050348533437)
- **Files git reads whole are now sized before git runs.** Before each reading, the change guard checks `HEAD`, `commondir`, `config.worktree`, `config`, `packed-refs` and `info/exclude` in the pinned directories against the same 2 GiB bound, and refuses past it with the largest named. An interview role that grows one of these files no longer holds the turn while git reads it. (iss-2610050429322910)

## [0.13.1] - 2026-10-05

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

### Fixed

- **`launch ship` refuses an uncommitted record move.** The release derivation, not only the ingest, now refuses (`uncommitted-records`, exit 1) a working tree whose terminal record folders differ from HEAD, naming every path, instead of returning a plausible cut that silently leaves out a record whose close is not yet committed; `abcd changelog` carries the same refusal. (iss-2610050259118177)
- **`abcd ahoy` names an abcd hook wired outside the plugin.** It reports every hook in the harness's user settings that runs abcd, and an abcd status line whose binary fails the trust checks, naming the file, the entry and the remedy, and session start names such an entry in one line, so a stale build that keeps recreating the old `~/.abcd` home is found rather than hunted down by hand; abcd never edits that file to remove a hook. (iss-2610050556323779)
- **The printed rename repair reaches every worktree.** The repair line abcd prints and documents is now one `find` that runs `git worktree repair` at each worktree's `.git` file at any depth, so a worktree named with a slash (such as `docs/<name>`) is relinked instead of left pointing at the old home; it says a `repair: gitdir incorrect` line is a link fixed, and `abcd ahoy` reports each store worktree still unlinked as `store.worktree_unlinked` with that worktree's own repair line. (iss-2610050728100598)
- **`dashboard start` never signals a server that has already exited.** A server that exits at once gets the exit grace instead of being treated as stuck when its configuration write fails, and start reaps the server itself, so it never kills a process group whose number may by then belong to another program. (iss-2610050859363813)
- **The status line is the one entry abcd writes in the harness's user settings, and only on a yes.** `abcd ahoy install` shows that entry's before and after and writes it only after an explicit yes, keeps a copy (the newest 10), reads the file back and restores it on a mismatch, wires only the recorded trusted PATH install and never records abcd's own verb as the previous command; the status verb writes nothing and is time-bounded, and uninstall restores the previous status line. (iss-2610050556383525)
- **An AI-written interview role can no longer stall the change guard with a huge tree outside the checkout.** What one reading reads outside what it owns, the targets of the links it follows and a hooks directory `core.hooksPath` names outside the tree alike, is held to 1,024 entries and 64 MiB in all, and a reading past it is refused promptly, naming the link or the configured `core.hooksPath` value, where the guard used to hash for minutes before failing closed. (iss-2610040847166532, iss-2610050315146044)

## [0.13.0] - 2026-10-05

These notes list what was added and what was fixed; a breaking change is an Added line that states the break, and nothing else is claimed about earlier behaviour until the composer can see the previous release.

### Added

- **Breaking: abcd's home folder is now `~/.abcd.noindex`, and abcd stops until you rename the old one.** On a Mac the desktop search indexer passes over that name, so a working copy, a run log or a transcript kept there sets off no indexing burst; a new install starts with it, and abcd never touches the computer's own search settings. While `~/.abcd` stands, every abcd command, every hook and the status line stops before writing anything and names the one command to run. In an agent session the safety check then blocks every command, the rename included, so run `mv ~/.abcd ~/.abcd.noindex` in a plain Terminal window, then the worktree repair line the stop prints, which reconnects the git worktrees kept in the folder before anything prunes them. With both folders present abcd stops, names both and moves neither. A managed project's conventions block keeps naming the old paths until `abcd ahoy install` runs in it again, and a script of your own that names `~/.abcd/` is yours to change: a link from the old name does not keep it working, because abcd takes any entry at the old name for the old folder and stops. See docs/how-to/upgrade-to-v0.13.0.md. (itd-2610030720038073, iss-2610040147016103)
- **Breaking: AGENTS.md is the one conventions file abcd writes.** Setup and embark write AGENTS.md and no separate copy for any tool, and prepare-this-repo scaffolds none. A project whose saved `docs.target` is `claude_md` or `both` stops at setup before writing anything, and abcd names the one setting to change (`abcd ahoy install --docs-target agents_md`, or `skip` for no block); the project still reads as managed and still uninstalls cleanly. An existing tool's file that holds your own words is left exactly as it is, with a loud warning that AGENTS.md stays hidden until you move those words across and remove the file; a file that only repeats or links to AGENTS.md is offered for removal and goes only on a yes. Setup also warns when an older version of your agent tool, or a conventions file in a folder above the project, would hide AGENTS.md. See docs/how-to/upgrade-to-v0.13.0.md. (itd-2610030814013772)
- **Breaking: a repository's `.abcd/config.json` can no longer hand a role to a command-line runner on your key.** Only a personal route, the machine's own configuration or your own invocation, sends a role to the `claude` or `opencode` runner; a repository's `roles.<role>.runner` is skipped with a note naming the file, the key and the machine's file, and the role runs on the host as if unrouted. To keep a runner route, set it in your machine's configuration. The `opencode` runner also launches with project configuration, other tools' instruction files and external skills switched off beside `--pure`, so a repository's instructions, settings, agents and skills no longer reach the run. See docs/how-to/upgrade-to-v0.13.0.md. (iss-2610020723185314)
- **Every question an abcd agent puts to a person is asked one at a time, in plain language.** A planning interview, a decomposition routing, a grill or any stop for a verdict asks one thing at a time, quotes the thing being decided in full, carries one concrete example of what each answer would mean, and offers options that widen rather than recommend: no starred default, no recommended label, and the way to decide later always offered. Deferral is recorded as an answer, and silence is never consent. The rule ships as a bundled rule domain, GRILL, so a session that never read the protocol follows it from its first prompt. (itd-201)
- **Every question abcd asks is built the same way, and a badly built one is refused before it reaches you.** Each carries a short label saying who it is for and which question it is ("Product Q2"), the thing being decided quoted in full in paragraphs and lists, one plain question, two to four options each with a label of a few words and a sentence or two on what choosing it means, and always a way to decide later. Nothing you need lives only in a side preview. A question with a starred or "(Recommended)" option, a side preview, or a part over its limit is refused naming the part and the limit, so it is asked again properly, and one that passes reads at 80 columns without scrolling. (itd-2610030810350727)
- **Connecting a model service from inside your coding session looks up the details and offers the choices.** abcd asks for the service's address and, on a yes, looks up the models it offers, with no key sent; it suggests the models you already use through other connections and narrows the full list as you type part of a name, and a service that lists no models asks for the name and says why. It then prints one command, with every file that command will write, to paste into a terminal: nothing is set up from inside the session. Where the service needs the key before it lists its models, that terminal step reads the key with the typing hidden, lets you pick a model, checks the pick with a real answer, and only then saves anything. (itd-2610030821294016)
- Commits the implement loop composes from the run's records, the pick commit and the sync merge, now declare `Assisted-by: abcd:<version>` (the release version, or `dev`) instead of `Assisted-by: None`; the attribution gate and the commit hook accept it as a third form and refuse a malformed abcd label. (iss-2610020726287561)

### Fixed

- The implement loop arms auto-merge only where an active ruleset on the default branch requires a person's approval, an approving review or a code-owner review with an owner named; otherwise the pull request is left open for a person and never armed later, so agent-written code no longer merges on CI alone. CODEOWNERS is read as the forge reads it: only the first file found (`.github/`, the root, `docs/`), and a line counts only when an owner follows its pattern. (iss-2609301858349258, iss-2609302205483845)
- The plain-Terminal interview's guard now stops the interview when a role writes through a linked `.git/hooks`, `.git/info` or `.git/config`, a linked hook or a submodule's linked hooks, reading each link where it leads; and when a role registers a worktree, plants a push receipt in another worktree, or repoints a sibling worktree's `commondir` or `gitdir`, naming the path. (iss-2610040639162928, iss-2610040739124513)
- The secret scanner's bundled patterns now know OpenRouter keys (`sk-or-v1-`), OpenAI's legacy key shape and its `sk-admin-` admin keys, as hard failures, and a plain `sk-` key of 32 or more letters and digits as a warning, so every redactor masks it and the guided connect refuses one typed where a model name belongs, while lint and the launch scan do not fail a committed file on it. (iss-2610040202190813, iss-2610040452174484)
- A failed model-service call's error quotes the service's answer only when it arrived whole; one cut off by the wait, the 16 KiB size bound or a read error is reported by its status alone and named as cut off, so the error can no longer carry the start of a key the service echoed. (iss-2610031210435016)
- abcd's home folder and every folder in it are created private to your account (0700) whichever command creates them first, the hook included, and the files abcd keeps an index in are written 0600; an existing home keeps its mode. (iss-2610032205304585)
- A repository's model route in `.abcd/config.json` that cannot apply no longer takes the configuration down or overrides yours: a route naming a model a configured keyless provider does not list, or a provider this machine has not configured where the machine routes the same name, is skipped with a note and the machine's route applies. (iss-2610020722584184)
- The OpenAI-compatible adapter asks for a streamed answer, so a long delegated step on a reasoning model no longer fails at a 120-second deadline: a five-minute wait for the first byte, a two-minute idle limit and a 30-minute total cap replace it, a plain answer is still accepted, and any limit or cancel closes the connection so the service sees the client go. (iss-2610030931521214)
- The shell guard warns on a recursive delete of a chain of parents (`rm -rf ../..`, `../../.`, `../../*` and their quoted, trailing-slash and `$PWD`-led spellings), of the trailing-slash glob of the parent or of `$PWD` (`rm -rf ../*/`, `$PWD/*/`, `${PWD}/*/`), and of `../.`, as it already did on `..` and `../*`; no spelling that warned or blocked before is allowed now. (iss-2610021542183618, iss-2610021547096336, iss-2609302306019245)
- An after-merge fidelity audit that judges any criterion not met or inconclusive no longer reads as a pass: the intent stays shipped, its Audit Notes carry an audit-owed flag naming each such criterion and the receipt, and one issue carries the re-run, which a drain can take. A later passing verdict clears the flag with a dated line and resolves every open owed-check issue for that intent and receipt, flagged or not, and concurrent ingests of one verdict file one issue, not one each. (iss-2608290820473197, iss-2609301913458174, iss-2609302207449478)
- The build loop opens a lane for a ready step only while a helper is free to take it, so a waiting step has no worktree on disk; and a lane whose landing finds no preflight receipt waits for its full check on its own while the other lanes carry on, shown as `waiting for its full check (since HH:MM)`. (iss-2610020730426636, iss-2610020730472210)
- Pull requests the implement loop opens pass the attribution check: the body ends with `Assisted-by: abcd:<version>` and one `Assisted-by:` line per model the lane's receipts reported, and the step refuses before calling the forge when a receipt reports no model. (iss-2610020727177336)
- The site's authorship tally counts commits declaring `Assisted-by: abcd:<version>` as their own figure, composed by abcd, beneath the trailer chart, never as a model, a vendor or assistance. (iss-2610020727129199)
- Setup and embark agree on a conventions file they cannot write: an AGENTS.md that is a folder, a FIFO or unreadable raises `marker.unreadable`, and a project folder that cannot take a new file raises `marker.unwritable`, each required and not offered as a fix setup cannot make; `abcd embark probe` predicts the refusal or skip `embark from` then reports, and their notes name the file alone, not its full path. (iss-2610032048280232, iss-2610032202256580, iss-2610032202263648, iss-2610032303183254, iss-2610032202259011)
- When `abcd ahoy install`'s settings change does not land or is declined, the result still reports the tools an earlier step installed and verified, and names each value flag it did not apply, such as `--visibility` or `--docs-target`, with its value, why, and how to apply it. (iss-2610031915495759, iss-2610032027321900)
- abcd's own setup questions keep the limits its question check enforces: each fits 24 rows at 80 columns with at most four options and every fact kept, the conventions-file question by dropping the two choices setup no longer writes. (iss-2610031236155833)
- The bare status board fits the terminal's width (80 columns off a terminal) with a hanging indent, prints its first three rows as words rather than raw values, indents its levels at two, four and six columns, and lists the next-up intent under Now alone. (iss-2610031207397996)
- A ledger verb that refuses now writes nothing: resolve, wontfix, link, defer, remedy, promote, disposition and admit over an id the ledger does not hold, and a malformed disposition of an item it does hold, exit 2 and leave no `.iss-alloc.lock` behind. (iss-2609302305500526, iss-2610021542528976)
- `abcd docs fidelity record` and `docs fidelity --apply` read a verdict's brief chapter the same way: the file name, the name under `04-surfaces/` and the repository path are accepted and saved as the file name, and any other path is refused when it is recorded rather than at apply. (iss-2609302306153318)
- The release cut's dry run marks each targeted intent the cut will move to the next release (`; the cut moves it to next`) and leaves a target beyond the cut unmarked, and the ingest moves exactly those. (iss-2610020718369838)
- The note under each derived changelog section now says a breaking change is an Added line that states the break, so a breaking release no longer opens with a sentence its own breaking lines contradict; sections already cut keep their text. (iss-2610020728592612)
- When `abcd site build` adds missing interface labels to `ui.json` and then fails, it names each label it wrote before the error, so a changed file never goes unmentioned. (iss-2609302210137965)
- `abcd lint`'s privacy rule no longer reports a LAN hostname for a lower-case Go selector chain passed as a call argument in a tracked `.go` file; every other file, and every redactor, keeps the full check. (iss-2610020840196926)
- Site pages no longer scroll sideways on a narrow phone: the record dashboard at 360 and 390 px, and record pages whose title or source path holds a long unbroken run, such as a timestamp-id ADR's path, now wrap. The overflow audit samples those records and names the element that widens the page, skipping any inside its own scrolling panel. (iss-2610040729344770, iss-2610040732240935, iss-2610040741103264)
- The command pages for `ahoy`, `capture`, `docs`, `history`, `implement`, `ingest` and `launch` now match the binary in the ten lines the v0.12.0 docs review found. Three v0.12.0 notes are corrected here: the ban on the word maintainer is a pattern in abcd's own repository's docs-lint settings, not a rule bundled with docs-lint; the v0.12.0 opening note's claim that changes to earlier behaviour go unclaimed sat above two breaking lines filed under Added; and only the prompt-submit salvage hook declares the 120-second timeout, while the other two keep the host's default. (iss-2609302306281487)

## [0.12.0] - 2026-09-30

These notes list what was added and what was fixed; changes to earlier behaviour are not claimed until the composer can see the previous release.

### Added

- **Breaking: the build loop names a lane's stages `stage`, not `step`.** A spec's pieces keep the word step; what a lane goes through (`worktree`, `brief`, `implement`, `validate`, `land`) is a stage in every JSON field that carries one: `performed` becomes `performed_stage` and `step` becomes `stage` in `abcd implement step --json` and `abcd implement receipt --json`, a loop refusal's `refusal.step` becomes `refusal.stage`, a lane's `lane.step` under `status.now` in `abcd --json` becomes `lane.stage`, and `abcd implement check --json` and the refusal it logs carry `stage`, with an operand outside its five refused as an `unknown stage`. The run state file moves to schema version 8: a run begun on v0.11.1 (schema version 1) is read as it stands and rewritten at version 8 by its next `implement step` or `receipt`, which an older abcd cannot read, so finish a run with the abcd that will keep driving it. A script, hook or host reading any of the old fields stops finding them; update it from the table in docs/how-to/upgrade-to-v0.12.0.md. (iss-2609291313276243, iss-2609292359485570)
- **Breaking: the command spellings kept for one release are gone.** `abcd ahoy dry-run`, `abcd ahoy identity-check`, `abcd version` (with `abcd version --check`), `abcd docs lint` and `abcd site check` are unknown commands, refused with exit 2; use `abcd ahoy --dry-run`, `abcd ahoy --identity`, `abcd --version`, `abcd update --check`, `abcd lint docs` and `abcd lint site`. Bare `abcd identity` and bare `abcd ahoy remote` now list their sub-verbs and exit 0 instead of naming a replacement; for the reports they gave, use `abcd lint identity` and `abcd ahoy --remote`. Search scripts, hooks and CI workflows for the old spellings; docs/how-to/upgrade-to-v0.12.0.md lists every replacement. (iss-2609251324599468)
- **A role can run through a command-line harness.** The machine's configuration enables a shipped runner with `runner.<name>` (the claude CLI, always launched with its bare flag so a target repository's hooks and servers do not run, or opencode) and routes a role to it with `roles.<role>.runner`; a role left unset runs on the host as before, and a repository that declares `runner.*` is refused. The runner gets the same brief, inputs and output contract as the host sub-agent, its answer is validated the same way and its transcript lands in abcd's own store. A runner's model route off its provider's allowlist is refused before anything launches, a harness binary or PATH directory another account can write is refused, and a model the claude harness reports outside a bounded plain shape counts as an unparsable answer, so it never reaches the run state. An absent, refusing or failing runner hands the role back to the host, each fallback writes a receipt naming the role, the runner, the reason and the route that ran, and the run summary counts fallbacks per runner and per role. So far the runners are proven against stand-in harnesses only: no real claude or opencode binary has yet run a role, and the fallback for a run with no host session is built in the core but not yet reachable from a surface. (itd-2609201916056194, iss-2609301557141123, iss-2609301557191251)
- **An OpenAI-compatible API adapter.** `oracle.api.<provider>` takes a `base_url`, a `key` given by name and a `models` allowlist, and a role or judgement pointed at `<provider>/<model>` runs over that protocol with the same prompt, inputs and output contract as the host sub-agent, its transcript captured into the same store and the provider, the model asked for and the model reported recorded per call; `abcd ahoy connect` sets a provider up. A model not on its provider's list is refused when the configuration is read, before any call. The allowlist alone decides: abcd bundles no vendor denylist, and an `oracle.denylist` entry the configuration writes still refuses a listed model it matches. With no provider configured nothing changes and no network call is made. (itd-2609081951381895, iss-2609300110451242)
- **One credential store for every external key.** `abcd ahoy credential <name>` explains what a credential unlocks and what works without it, and stores it in the home named with `--home`: `external` (an environment variable, or a field of another tool's configuration file, of which abcd keeps only the pointer), `abcd` (the owner-only `~/.abcd/credentials.json`) or `keychain` (the platform keychain, which the explanation recommends); the value is read from standard input, and nothing is asked interactively. The API adapter and the site setup resolve keys by name through the store, and a name that resolves to nothing is refused naming the command that stores it. The `abcd` home refuses to write inside a git working tree, including through a home directory that is itself a symlink into a checkout, and the store reads and writes its index through the one `~/.abcd` it opened. The keychain home is so far exercised in tests against a stand-in, not a live keychain. (itd-2609221017023290, iss-2609290259108077, iss-2609290300313698)
- **The status board shows Now, Next and Later.** Bare `abcd` and the site's Status page compute the block from the record and store nothing: Now lists every intent whose lane the build's state file shows started, with its lane state, and names the head of `abcd build next`'s pick order as next up; Next lists the planned intents the readiness gate reports READY, in pick order; Later gives the planned intents that are not READY, with the failing check, then drafts. An intent in a lane is listed under Now only. The text board gives Later as a count, while `abcd --json` and the site keep its rows. The next-up head passes the record checks `abcd build next` runs (open questions, the claim sections, `blocked_by`, the spec's steps), though not its peers check. A managed repository's `site-src/ui.json` written before the block's labels existed keeps building: `abcd site setup` and `abcd site build` add each missing label with abcd's default words and name it on stderr. (itd-2609212103568351, iss-2609292011569133, iss-2609291803334904)
- **An intent can name the release it must land by.** `abcd intent plan --target <vX.Y.Z|next>` or `abcd intent target <itd-N> <vX.Y.Z|next>` writes `target_release` on a planned intent, and record lint refuses it on a shipped or superseded one. `abcd launch --dry-run` and the release cut list every targeted intent not yet shipped, in text, in the receipt and in `--json`, and proceed; at the cut, each target the release passes becomes `next`, and the status board marks a targeted intent with its target. (itd-2609212103572513)
- **A cut release gets a retrospective.** `abcd reflect <release-tag>` (`/abcd:reflect`) runs an interview seeded by the intents the tag shipped, read the way the release cut reads them, with their audit notes and the release's changelog section, and writes `.abcd/development/retrospectives/<release-tag>/README.md`. A shipped intent with no audit notes is named and `abcd intent audit <itd-N>` offered first; a tag that shipped no intent is refused. A packed lifeboat carries every retrospective, and embarking from one shows the predecessor lessons most like the new voyage's brief. A retrospective written while an embark runs makes the embark fail loudly rather than being replaced. (itd-24, iss-2609301245517138)
- **A coherence pre-pass before the planning interview.** `abcd intent prepass <itd-N>` assembles the brief's invariants, the principles and a one-line index of every other intent beside a draft for the host to judge, and `--findings-json` writes the resulting questions into the planning brief under the local tier: each invariant the draft appears to conflict with, quoting both lines; each sibling it overlaps, with the four answers (keep both, bundle, supersede, refine) and any recommendation given in prose, never as a marked option; and each concern it cannot anchor to a named record, marked unanchored. The draft and its siblings are left unchanged. (itd-42)
- **The brief must describe what ships.** In a repository that carries a brief, `abcd spec close` refuses to move an intent to shipped, and the release cut refuses over every intent shipped since the last tag, while the brief lags a surface: a deterministic layer refuses, with no oracle, any verb, sub-verb or agent no brief chapter names, and a host-delegated layer refuses on a confirmed false sentence and fails closed when no reviewer answers. `abcd docs fidelity` runs the gate, `--report` only reports, `--apply` writes the reviewer's drafted brief edits and flags each for review, `--autonomous` does the same for an unattended run, and `abcd docs fidelity record --verdict-json` records a verdict. No backlog file exempts a surface, a recorded verdict that names a false brief sentence cannot let the change through, and a drafted sentence or replacement spanning lines or over 2048 bytes is refused. (itd-60, iss-2609301251469172)
- **A dependency bump can land without a person re-authoring it.** `abcd launch scaffold --dependency-reauthor` writes a workflow that re-authors a declared bot's bump as the repository owner when its diff touches only one declared ecosystem's manifest and lock file, names the bot and the workflow in the message with `Assisted-by: None`, updates the pull request and records each re-authoring; any other diff, bot or ecosystem is left alone and the run says which test it failed. The attribution gate is unchanged and still refuses the bot's original commit. The workflow is proven offline so far: the first live bump waits on the repository's GitHub App and its secrets. (itd-2609221842494980)
- **Session URLs and tool footers are kept out of committed text and the build loop's posts.** A live agent-session URL and a tool's generated-with footer are refused by `abcd lint`'s privacy rule in any committed file, by record-lint's `harness_leak` rule in the record and the docs, and by `abcd lint outbound`, which judges a commit message or any text given to it. The build loop strips either shape from the pull-request title and body it posts. Nothing scrubs other posts, such as a hand-opened pull request, an issue or a comment, so re-read and strip those after creating them. (itd-152)
- **abcd names the product thinker or the technical facilitator, never the maintainer.** The command pages, rules, brief, principles, docs and rendered text say which of the two roles they mean, and docs-lint's banned-token list refuses the word maintainer. (itd-2609212137129937)
- **The rules loader teaches the shell hazards before shell work.** A SHELL domain is built on every rules load from the hazard registry the guard enforces, one lesson per entry and one recall term per command head; a repository's own `.abcd/guard.json` entries are taught marked `(repo)`, and a `guard.json` the guard refuses is named on stderr and never taught. A repository entry's `why` and `successor` are capped at 1,024 bytes, so one entry cannot crowd the other domains out of the injection budget; under a disabled registry each lesson opens `Hazard (guard off)` rather than claiming a refusal; and an override that withholds lessons names the repository's own among them. (iss-151, iss-2609300756163382, iss-2609300916451435, iss-2609300916459279, iss-2609300916465620)
- **An armed gitleaks reaches every scan.** Capture, history, memory, the launch scan, the privacy lint, `disembark pack` and the other write paths report what an opted-in gitleaks finds, not the history capture alone. With gitleaks armed but not installed, the launch scan and `pack` fail closed, the privacy lint errors, and the write paths write on the native scanner and name the gap in their receipt, `abcd implement record --transcript` included. (iss-2608291814575788, iss-2609301307566557)
- **The implement run log counts agents and says what it cannot see.** `abcd implement log` counts the agents a session's own `agent_start` and `agent_end` lines declare alive, refuses an `agent_start` past the session's ceiling, and takes a `ceiling_overrun` event; `abcd implement check` reports `agents_alive`, and `abcd implement report` counts overruns and their minutes per mode and session. `implement log` refuses a `lane_close`, `agent_start` or `agent_end` missing a field the report needs, and the report names lines lacking a required field (`missing_fields`) and events whose lines stop more than six hours before the run's last line (`coverage`). An agent started outside the log stays invisible to the count. (iss-2609240646542516, iss-2609240646549900, iss-2609240646555891)
- `abcd hook prompt-router --json` writes `{text, injected, active}`, naming the full active-domain set on every prompt, so a client that snapshots injected rules can drop a domain that left the set; the kill switch is an empty list, and a domain that leaves and returns is injected again. (iss-2608261550580260)
- A stored transcript records its route in `source_kind` (`native` or `import`) and the tool that produced it in a new `source_tool`, so an imported transcript keeps its source harness; records written before the split read under both labels without a rewrite. (iss-2608230752354928)
- `abcd build --session <id>` claims the intent in the shared run state when it creates the run, so another checkout building the same intent is refused at its peers check from the start; a build without `--session` holds no claim and says so. (iss-2609252050506863)
- `abcd launch manifests --tree public|dev [--root <dir>]` runs the manifest lockstep check over a named tree, read-only, exiting 0 when consistent, 1 on drift and 2 when unreadable. (iss-2609261423222935)
- The filing-time match against the record runs on every route that files an issue: `abcd inbox promote`, the intent consistency pass, the reading ingest and the promote of a reading item, as well as `abcd capture`. (iss-2609281911024185)
- `abcd ahoy remote apply` and `abcd site setup` explain a missing gh and offer its Homebrew install, run only on a yes typed at a terminal; `--yes`, a piped answer and a run with no terminal decline with the command to run, and `abcd ahoy --remote` never installs. (iss-2609281911024838)
- `abcd capture wontfix --duplicates <iss-N|itd-N,...>` writes the typed `duplicates` link, checked for shape, self-reference and existence before anything is written. (iss-2609291118049254)
- record-lint's `stale_edge` rule flags a planned or draft intent whose `builds_on` or `blocked_by` names a superseded intent, naming the successor its chain ends at, and `edge_cycle` flags a `builds_on`/`blocked_by` cycle naming every record on it; both warn. (iss-2609300903497125)
- A committed `.githooks/prepare-commit-msg` writes the `Assisted-by:` trailer from `git config abcd.assistedBy` when git prepares a message, so a plain `git revert`, a cherry-pick, an amend or a squash reaches the attribution gate with its trailer; with the key unset it writes nothing, and it never writes `None`. (iss-2609251125591539)
- The prefer-sota principle, and the bundled OPINIONS rule that points at it, say a remedy proposed for an issue or chosen in an autonomous run cites its grounds, including a primary-source state-of-the-art check where the fix depends on outside practice. (iss-2609292159470796)
- The ready-intent and open-spec next moves say that closing the spec ships the intent when no other open spec names it. (iss-2609100508566033)

### Fixed

- **`abcd guard` blocks a recursive delete of the root or the home.** The bundled registry's `rm-rf-root-or-home` blocks `rm -rf` of `/`, `/*`, `~`, `$HOME` and `${HOME}` and their slash and star forms, and `rm-rf-working-directory` warns on `*`, `.`, `..`, `./*`, `../*` and `.*`, where a bare `rm -rf /` was allowed. The compare reads the spellings a shell resolves to the same place, bare and through `sh -c` or `bash -c`: repeated separators and `/./` segments, a `..` folded after the root, the home, `$PWD` or a relative start, a run of `*` as one star, a dot-led glob segment that can match `..` (bracket expressions included), trailing-slash globs such as `/*/` and `~/*/`, and a separator run before `$HOME`. (iss-2609282105242542, iss-2609290625482831, iss-2609290745243990, iss-2609290925320493, iss-2609290925333487, iss-2609290925346181, iss-2609290929129725, iss-2609291233390280, iss-2609300057462186)
- The root-or-home rule reads a variable operand as the set of texts it can print: its written spelling (`$HOME`, `"$HOME"`, `${HOME}`, a backslash-newline inside the name, a brace group), a default's or alternative's word however it is quoted (ANSI-C and locale strings included), a trim, replacement or substring that can leave only `/` or the home, indirect, positional and special parameters such as `$!`, and an expansion that can print nothing beside a root, so `rm -rf ${DIR:-$HOME}`, `rm -rf ${X%%*}/` and `rm -rf $!/` block while `${DIR%/}`, `${f%.txt}` and `${p##*/}` stay allowed. (iss-2609290321312087, iss-2609290419119456, iss-2609290426544292, iss-2609292320015665, iss-2609300009506126, iss-2609300009581165, iss-2609300057304812, iss-2609300057311045, iss-2609300057326778, iss-2609300057467536, iss-2609300651133651)
- A line that assigns `IFS`, directly or through a name built from an expansion in any place bash assigns through (`export`, `declare`, `read`, `printf -v`, `eval`, arithmetic and the rest), makes the root-or-home rule treat unquoted defaults, alternatives, trims, replacements and `$HOME` or `$PWD` as split, so `IFS=x; rm -rf ${U:-x/x}` blocks. (iss-2609300057318410, iss-2609300651115290, iss-2609300726507446, iss-2609300812525892)
- The root-or-home rule no longer blocks everyday clean lines: a positional slice such as `rm -rf "${@:2}"` reads as the parameters' value, and a colon default such as `rm -rf "${1:-build}"/*` is read without an empty value it cannot print, while `${@:-w}` and `${*:-w}` keep the empty value their parameter-count test allows. (iss-2609300651122268, iss-2609300651127327, iss-2609300726419415)
- A command name, subcommand or flag spelled with a bracket expression the guard cannot decide, such as `r[[:lower:]] -rf /` or `git clea[[:lower:]] -fd`, is compared with that span read as a star, so it blocks or warns as its expansion would. (iss-2609291233468970)
- The shell guard reads more of what bash runs: a parameter expansion is an unknown word, so a dash glued to a variable (`git push --$X`) or a variable in command position blocks as its command-substitution twin does; kill-by-search follows a search fed into `xargs kill` through an unquoted here-document or an inherited pipe; a here-document a substitution opens and never reads refuses the line; and a pending here-document beside an unterminated substitution no longer panics the tokenizer. (iss-2609251824244354, iss-2609270036253187, iss-2609290521415701, iss-2609290625381759)
- The bundled guard registry blocks `abcd source ledger --flip`, leaving the flip to a public citation to the person. (iss-2609252007448074)
- The guard's command page and hook help state that it adjudicates only the shell and question tool calls the hook manifest hands it, so a hazardous call through any other tool is neither checked nor warned about. (iss-2609091955574760)
- **A refusal no longer repeats a value a host payload chose.** The ideate recorder, lifeboat review, intent audit, the reading ingest, the intent consistency ingest, scribe, release, the implement loop's lane receipt and the memory page ingest describe a refused value by its length or redact it through the canonical scanner instead of quoting it; the memory writer seals the secret in a page filename it refuses; and the owed-audit listing withholds a dead-letter reason's tokens that name the local tier. (iss-2609090951295881, iss-2609290033521472, iss-2609290043245353, iss-2609290144116254, iss-2609290218032954, iss-2609290300462829, iss-2609290300464268, iss-2609290411321963, iss-2609252038344132)
- The secret scanner finds a token glued behind a letter, a digit or an underscore, in the percent-decoded and JSON-unescaped views too, so the launch scan, every store-before-commit redactor and refusal redaction seal it; a sweep that cannot be built fails those paths closed. (iss-2609290541525428, iss-2609290551363398, iss-2609290743362554)
- `abcd launch ship --changelog-json` scans the rendered changelog section and release page with the canonical scanner and refuses a secret, a key, or the caller's own home or identity with reason `privacy`, naming the kind and the line but never the matched text. (iss-2609290405381338)
- The payload byte scan reads more document metadata for a person's name: EXIF and TIFF person tags (Artist, Copyright, XPAuthor, CameraOwnerName) and a Canon MakerNote's owner name, IPTC person datasets and their text-keyed siblings, and PDF text strings written in hex or with octal escapes, so a short single-token name there is kept as a finding rather than dropped as chance. (iss-2609261659051539, iss-2609261831352258, iss-2609291653241690)
- The scanner no longer masks the repository owner's handle in an `owner/repo` slug that names a sibling repository on GitHub; the owner alone and other owners stay findings. (iss-2609291409053602)
- The privacy lint reads an escaped Windows home path at any escaping depth, record-lint's `harness_leak` rule reads the issue ledger, and Homebrew's Linux prefix reads as a system account rather than a person's home. (iss-2608301306580014, iss-2609290845269642)
- The public banlist gates the plugin surfaces the shipped artefact carries (`commands/`, `agents/` and `hooks/`), as it gates the README and `docs/`. (iss-2609261457358637)
- A custom secret pattern whose boundary-free form cannot compile no longer turns the scanner's junction search into a per-byte walk for the whole pattern set. (iss-191)
- **Output no longer prints a checkout's absolute path.** The status board and `abcd --json`'s `dir`, `abcd peers`, the capture verbs and the other surfaces show a path under the home directory home-relative and one outside it by its directory name, and the board's first line masks escape sequences and bidi controls in the checkout's name. (iss-2609251823560369, iss-2609281329007423, iss-2609281613094952, iss-2609281736483740)
- **Every file abcd trusts in `~/.abcd` is reached through the directory it judged.** A symlinked `~/.abcd` is refused by the machine credential store, the PATH-entry and cache-attestation records, the hook shims and the history registry, as the rules loader already refused it; each level below the home is opened by descriptor, and one every account can write or another account owns is refused; the status-line settings are read through the same check; the history registry loads and writes under the lock it took; and lock files are created owner-only. (iss-2609260958587561, iss-2609281017573862, iss-2609281129171021, iss-2609281310017733, iss-2609290656480443, iss-2609290656491358, iss-2609291246244867)
- Two abcd processes on one machine no longer make one refuse its own `~/.abcd` configuration as swapped: a file atomically renamed into place between the check and the read is judged afresh, up to eight times. (iss-2609290518278152, iss-2609291157309818)
- The append primitive refuses a symlink planted between its check and its open, the implement run state refuses a symlinked log and reads a claim whose session or lane is not a name as unreadable, and every lock descriptor is close-on-exec, so a child that outlives its parent no longer keeps a lock held. (iss-2609281229109140, iss-2609230720193756, iss-2609300109005165)
- ahoy's rewrites of `.abcd/config.json`, the `.gitignore` block and the agent-instructions marker block, and the release cut's CHANGELOG writes, run under a file lock; the store locks move onto shared primitives that still exclude an older binary, and the history store's lock gives up after two minutes instead of waiting without end. (iss-127, iss-129)
- The update notice is shown once across any number of concurrent session starts. (iss-2609300939590291)
- Transcript records are written owner-only (0600) under an owner-only chain, a records directory or legacy record left wider is narrowed, and a records directory another account owns is refused naming that account, without write wording on a read verb. (iss-2609012029343438, iss-2609291610432030, iss-2609291731336469)
- A symlinked `.abcd`, `.abcd/development` or `specs/` is refused rather than followed by the spec store, the ADR mint lock and scribe's run directory; the bare reading render lists its stages through the one root it opened; and the drain rule refuses a linked decision store. (iss-2609012037137250, iss-2609012043432648, iss-2609300841466575)
- `abcd update` creates its staging file exclusively and without following links, so a symlink planted at `.abcd.new` is removed, never written through. (iss-2609300055241043)
- `abcd ahoy install` on a cold cache writes no PATH entry a plugin update would strand and names the install one-liner to run first; it removes abcd-owned dangling PATH entries once its target works, never an unowned one; and a stale binary refuses before any write, the `--bin-dir` writability probe included. (iss-2609100506263330, iss-2609280932480608, iss-2609291942529461)
- After an update abcd says `abcd updated from X to Y` once, from the installer, `abcd update` or, for a swap the hook made unseen, the next session start; `abcd --version` and bare `ahoy` note when the session's plugin root differs from the running binary's. (iss-2609291942520919, iss-2609020113012227)
- ahoy's config gaps name the flag that answers them (`--visibility`, `--docs-target`, `--oracle-backend`, `--scan-deep`), a `--yes` run says up front that values are still asked, every JSON list renders empty as `[]` rather than `null`, an existing `.abcd/rules.json` is kept rather than replaced by the skeleton, and the drain-rule offer is asked only at a terminal, so a piped answer stream no longer shifts. (iss-2609120447486547, iss-2609120447487070, iss-2609281931185016, iss-2609300711394491)
- Consent questions no longer read standard input redirected from `/dev/null` as a terminal, and a gitleaks or trufflehog that PATH resolves inside the checkout no longer counts as installed. (iss-2609300905174086, iss-2609300905225841)
- The hook shims refuse a PATH candidate whose file is world-writable, and every salvage hook entry that runs the bootstrap declares a status message; the every-prompt entry (UserPromptSubmit) also declares a 120-second timeout, while the before-command (PreToolUse) and before-compaction (PreCompact) entries declare none and take the host's default. (iss-2609020352438590, iss-323)
- A repository route in `.abcd/config.json` with a malformed name or value is skipped with one sanitised diagnostic instead of taking every provider command down; `ahoy connect`, `ahoy credential` and bare `ahoy` name each skipped route; a route whose agent's role setting does not point at the routed connection is refused naming `oracle.roles.<agent>`; and an API answer that reports no model is refused, so every recorded call names what answered. (iss-2609300929557796, iss-2609300805090515, iss-2609291925582287, iss-2609300805371434)
- `abcd drain` hands a deferred record back when the checkout holds no release tag or only one older than its `deferred_after`, naming `git fetch --tags`, and refuses a candidate record with a duplicated key or an id its filename contradicts. (iss-2609300711394709, iss-2609300711402515, iss-2609300841407812)
- The build loop's records commit names the model the lane's receipts report in its `Assisted-by:` trailer and runs the repository's hooks; a zero-padded issue key is refused; quoted text in a lane brief can no longer close its fence; and a handed-back run names its run directory as the way out. (iss-2609301046433372, iss-2609301128211767, iss-2609301128253254, iss-2609301303434847)
- The blocked pre-start check settles a blocker whose supersession chain ends at an accepted ADR or in `disciplines/`; every backoff in the run log carries its reason and measured minutes; and `abcd implement report` counts a session that joined up to a minute before a window's mode was set in that window. (iss-2609300751191426, iss-2609231206196407, iss-2609240646544930)
- Under `--json`, an unknown flag is answered with the error envelope on stdout at exit 2, and `abcd update --json` writes one document on a refusal. (iss-2609292352131344, iss-2609282105241960)
- `abcd help --agent` refuses naming `abcd --help --agent`, the people block reads the same under `--help` and `--help --agent`, and the CLI reference says the second form adds the agents-and-hosts verbs. (iss-2609251645374557, iss-2609251645376019, iss-2609251645376219)
- The routing lines name a verb once, never `abcd abcd`; `abcd reading ingest --route` gives the output read's own refusal; `abcd site`, `site build` and `lint site` find the checkout from a subdirectory; a re-run of `launch ship` between the cut and the tag gives the release-in-flight refusal; embark's walk refusal names the lifeboat path; and `abcd ideate record` tells a reframed verdict from a killed one. (iss-2609251606543515, iss-2609251606553359, iss-2609251750202525, iss-2609252117203691, iss-2609252004013212, iss-2609100508573400)
- `abcd capture disposition` encodes hidden runes in its grounds and exit condition; `capture defer` past the same anchor rewrites that cycle's deferral instead of adding a second; `capture list` ends each row with a one-line summary; `abcd intent audit`'s issue drift names the ledger it read; the early spec-close impact refusal names `abcd intent plan <itd-N> --impact`; and `abcd inbox` names the sender of a report it cannot read. (iss-2609251823551349, iss-2609251823555125, iss-2609240307549105, iss-2609251235119402, iss-2609240646522330, iss-2609240133234244)
- The admission ordering gate refuses a hand-placed marker with no matching run directory and manifest, the widening-run summary stands down on a contested or unreadable admission, and a `resolved:` or `deferred:` label mid-sentence in an open question no longer counts as settled. (iss-2609251842111593, iss-2609251842112266, iss-2609260932374727)
- **The record gates read what they claim.** Two ADR files claiming one id are refused and the resolver names both; a byte-order mark is read alike by every frontmatter reader; a quoted null in `superseded_by` is a string on the lifeboat path and an empty collection there is no successor; a disposition whose item contradicts its directory is a blocker; a markdown-named link at a store root is reported; a non-markdown file in a lint config's `roots` is a configuration error; the three-tier layout check finds `NEXT.md`, `scratch/` and `logs/` in any case and at the `.abcd/` root, and `NEXT.md` at any depth of a committed tier; and no configured path may reach into `.git`. (iss-2609301000153822, iss-2608221126066379, iss-2608241347321758, iss-2608301744300631, iss-2608301203525338, iss-2609261208193041, iss-2609281045487620, iss-173, iss-2608291814578333)
- The plugin no longer lists `abcd:README` and `abcd:CHANGELOG` as agents, and record-lint's `agent_contract` defaults its prompt-version log to `.abcd/development/agents/CHANGELOG.md`, outside the directory a harness loads whole. (iss-110, iss-2609290630234596)
- The reading corpus's exclusion floor reads frontmatter to the same close as the canonical reader, a principle titled in setext form carries its title into a reading, and `abcd reading assemble` reports a run written outside the run directory as ingestable, with its ingest line. (iss-2609281627055603, iss-2609261140284421, iss-2609091648476051)
- The launch listing reads export attributes from the archived revision, as `git archive` does, and on a git too old to do so while the index differs it refuses with the remedy. (iss-2609260933592838)
- `abcd docs cite refresh` refuses a redirect from https down to plain http and queues the citation as blocked rather than broken. (iss-2609012037440084)
- Path redaction states its name boundary once, so the error scrub, the install receipt and the store redactors agree on a home path followed by `.`, `-old` or `_x`. (iss-2608292037564347)
- The bundled COMMITTING rules tell an agent to commit as the human, never a tool or bot identity, and to re-read and strip a session URL or generated-with footer from a pull request, issue or comment after creating it. (iss-2608210923437502)
- Command pages and help match the binary: the `disembark` hint lists `pack` and its other sub-verbs, `docs cite confirm --receipt` describes the receipt schema, bare `abcd lint` says it checks every target but outbound, `/abcd:decide` says it needs abcd 0.8.0 or later, the record dispatch says both id shapes resolve, the intent page says `grounds.redacted` is omitted when zero, the capture page states the resolve-on-the-carrying-branch convention and the rebased-series case of `capture reframe`, the ingest page carries the author-name conventions for a citation, and `prepare-this-repo` says the lint config `ahoy install` seeds is committed. (iss-2609240519413467, iss-2609240519418856, iss-2609282105240689, iss-2609061503374089, iss-2609120452369809, iss-2609151150180399, iss-2609190338070038, iss-2609261325441711, iss-2608210923438110, iss-2609240519427388)
- The terminology page describes the memory retrieval that shipped, the writing-style page names `harness_leak`'s own escape, the verification matrix uses the current audit and review names, and the brief names the twelve shipped verbs and agents it had no chapter for. (iss-2608221254560250, iss-2609020833531987, iss-2609231101102072, iss-2609300839021188)

## [0.11.1] - 2026-09-28

These notes list what was added and what was fixed; changes to earlier behaviour are not claimed until the composer can see the previous release.

### Added

- **A wrong commit identity is caught before the first commit.** `abcd ahoy` compares the identity a commit would actually carry, author and committer alike, whatever git config or environment set it, with the identity the repository pins. When they differ it proposes the pinned (else global) identity and writes repo-local config only after you confirm at a terminal; outside a terminal it reports and writes nothing, and a tool's default identity reads as a divergence. It never rewrites git config silently. (itd-131, iss-62)
- **A managed repository that is not a plugin gets the release gate.** The repository declares its artefact kind once in `.abcd/config/artefact.json` (`ahoy install` writes it), and `launch --dry-run`, `launch ship` and `launch scaffold` run against it with the changelog-driven gate, the deferral read and the derived version unchanged. `launch scaffold` lays the gate workflow beside a release workflow the repository already has, leaves that file byte-for-byte as it was and prints what to add to call the gate; a kind abcd does not know is refused by name with the accepted set, and a missing declaration is refused naming its home. (itd-2609150819432059, iss-2609061432214212)
- **`abcd site setup` sets up a managed repository's site.** It writes the site composition, the render-then-deploy workflow and the environments, and prints the step left for you; with a hosting credential configured it also creates and routes the host through the one provider adapter that ships and reports the live address. The site renders abcd's own page set from that repository's record, pages can be switched off in its configuration, and a second run with nothing changed writes nothing. (itd-2609061543533170)
- **A new record is matched against the record at filing.** `abcd capture` and a quoted-text `abcd intent` create compare the new text with the issues or intents already held: a likely double is written with a `duplicates:` or `refines:` link naming the candidate and the match is printed, nothing is refused or dropped, and `--json` lists near misses below the threshold with their scores. Removing the link leaves an ordinary record. (itd-2609212137116617)
- **The status-line badge is true at every stop.** In a managed repository it reads exactly one of `abcd-managed`, `waiting on the product thinker` or `waiting on the technical facilitator`, and an unmanaged repository shows nothing. While the mode reads managed the guard refuses an agent's question to the human, naming the two settings and `abcd mode`; the next human message resets the mode to managed and says so in one line. The badge's colour ends at the badge, so the rest of the row keeps the host's own styling. (itd-2609212130146198, iss-2609170627427239, iss-2609170709035405)
- **Consult sources you cannot cite.** `abcd source` keeps a local-only corpus (`~/.abcd/sources` by default, a git repository with no remote) with a CSL-JSON bibliography, where a source's folder is its classification, and `abcd source ledger` appends one line per influence on a decision. Citing is two gates: the source's permission must allow it and the flip is a new ledger line you write, refused naming the gate otherwise. `abcd source cite-check` reports offending sources by key only, `abcd source sync-banlist` generates the confidential entries into the repository's private banlist, `abcd source declassify` moves a published source to public, and with no corpus every corpus step says it did nothing. (itd-76)
- `abcd banlist migrate` keys a legacy, unkeyed private banlist store in place so every line keeps matching what it matched; each legacy refusal names it, and the pre-commit guard names it once per working tree instead of warning on every commit. (iss-2609252007433563)
- **Owed fidelity reviews are listed.** Bare `abcd intent audit` names every shipped intent whose review is owed with its receipt and the command that re-emits the request (one with no marker is listed as owed, its receipt minted on re-emit), and a dead-lettered review under its own heading with its reason; bare `abcd intent` carries the owed count, and `abcd <itd-N>` names the owed review as the next move. The listing writes nothing and nothing refuses on the debt. (itd-2609150819445595, iss-2609100509537730)
- `abcd intent audit --owed [--max <n>]` works through the owed reviews oldest first and hands the host the next request, and the plugin page runs the reviewer and ingests each verdict exactly as a single audit's; the cap names how many remain, with no reviewer reachable every entry stays owed rather than failed, and a spec close still only enqueues. (itd-53)
- **Intents that ship together plan as a bundle.** `abcd intent plan itd-A itd-B --bundle <name>` mints one shared spec naming both, stamps each `kind: bundle-member`, moves both to `planned/` together and refuses a member that blocks another; closing the shared spec ships every member. `abcd intent reclassify` changes a record's kind, or supersedes it with `--by` and `--reason`, in one write, and the record lint refuses a planned intent whose kind does not match its shelf. `intent plan` on a planned intent with no spec mints and links one in place, with no bucket move. (itd-34, iss-2609211738504433)
- **One glossary page maps the record families.** Intent, spec, step, bundle, issue, release and status each have one row with the definition, what it groups, what groups it, its lifecycle folders and the verb that moves it; phase, milestone and roadmap are marked superseded with their successors named, and the record lint refuses an entry whose `not_to_be_confused_with` names nothing on the page. (itd-2609211913453478)
- **A review names the commit it read, and the board says how stale it is.** A dated review folder's summary carries `review_of_commit`, and the reviews gate refuses a folder without it (the three that predate the rule are named as legacy). The bare `abcd` board lists each review with the commits the default branch has moved since its pin and flags one past twenty for a re-run, and `--json` carries the rows and the threshold. (itd-28)
- `abcd intent consistency [<itd-N>]` runs a cross-document pass over the brief and the intents: abcd assembles the input and validates what the host's reviewer returns, writes a dated report quoting and locating both ends of each contradiction (terminology, premise, scope, sequencing, naming) with the commit it read, and files each finding as an issue, linking one the ledger already holds instead of filing it twice. The brief and the intents are left unchanged. (itd-48)
- **`abcd ahoy install` explains a program before it asks to install it.** From abcd's own registry it states what the program is, whether it is optional or required for the capability, what works without it, what it would do and the exact install step. An install runs only on an explicit yes typed at a terminal or given with `--install-tool` (a piped yes and `--yes` never install a program) and reports what it ran; a no leaves the capability on its native default and says so. The registry covers gitleaks, which it can install through Homebrew, and gh, which it explains. (itd-63)
- `abcd ahoy install` explains each settings question in plain language above it (what is being decided, and what each answer means, costs and needs) and ends with a plain-language summary of what it wrote, why, what was declined and what is left to do; the plugin page relays both verbatim. (iss-163, iss-164)
- `abcd capture admit <rdi-N> --grounds "<why>"` records an admission of a widening item as one act, and `abcd capture surprise --occasioned-by <id> "<what>"` writes a surprise as its own record; an admission is refused until the comparative reading over that run has been ingested or recorded as not exercised, `abcd <id>` dispatches on `adm-N` and `srp-N`, and the outstanding report names widening items that carry neither an admission nor a declined or held disposition. (itd-2609020625400194)
- `abcd capture reframe --occasioned-by <rdi-N|dsp-N|srp-N> --grounds "<why>"` records a frame rewritten because of a reading: what occasioned it, a fingerprint of each of the frame's three surfaces before and after, which changed, and the grounds, with the prior text kept on the local side; `abcd <id>` on a reframe reports all of it. (itd-2609020625402518)
- `abcd scribe assemble` builds the scribe's context from the ledger's allow list alone and writes a manifest of what it passed, and `abcd scribe ingest --scribe-json <path>` validates the scribe's return through the capture verbs' validators and refuses a payload that authors anything. Every reading and scribe assembly carries a per-run stamp, and the session store can report a retained transcript carrying both stamps of one run. (itd-2609020625402599)
- A principle can declare typed claims: what kind of claim it makes, what it is about, the comparison that produced it and the evidence it rests on. A reading is sent the statement without its keys or citations, the record lint reports a principle resting on a scope condition dispositioned as falsified, and an existing principle without the keys is reported as untyped, not wrong. (itd-2609020625405170)
- `abcd lab` mints, preflights, records, sweeps and harvests a lab in a machine-scoped lab store, writing nothing into the repository: `preflight` checks harness isolation and the dual binary, `sweep` lists every instance of a retracted pattern and fails on an unapplied correction, `harvest` assembles the findings in the lifeboat's section shape with the probes cited, and a refusal by the verb's own gates halts the lab as a recorded finding. The procedure is a discipline record. (itd-2609212137128014)
- `abcd capture defer <iss-N> --after <tag> --reason <text>` writes the `deferred_after` and `deferral_reason` keys the release cut reads, with a dated Deferral section, and refuses a tag other than the current anchor, an empty reason, a record that is not open, or a grade other than major or critical. (iss-2609181223260994)
- `abcd history capture --session <id> --all [<path>...]` stores a session's main thread and every sub-agent transcript found under the paths or the configured ingest roots. There is no current-session default: the running session's id is not exposed to abcd. (iss-2609202046145653)
- `abcd hook session-end` and `hook subagent-stop` write one JSON result line to stdout under `--json` on every path (outcome, captured, ids, bytes, reason, and the session id), still exiting 0, so a caller no longer has to match stderr text. (iss-2608261550596333, iss-2609260221577624)
- **A verb's help shows how to call it.** Every verb that requires an operand or flag carries a worked example in its `--help` and the CLI reference, held by a test to the verb's real flags, and a refusal with more than one unmet requirement names them all with the usage line at once. The `history discard` and `capture disposition` usage lines now declare `--yes` and the conditional `--grounds` or `--exit-condition`. (iss-2609100508565741, iss-2609100531051385, iss-2609260002152124)
- `abcd intent --json` carries an `intents` array: each intent's id, title, bucket, whether its acceptance criteria are real or still the seeded placeholder, and the filing date its id encodes. (iss-242)
- `abcd capture` says when the record it just wrote is not in git (a stdout line and an `uncommitted` JSON field), and the status board marks and counts uncommitted records. (iss-2609100508570527)
- Every capture verb names the checkout and branch whose ledger it addressed, on stderr and as a `ledger` member in `--json`, and so does the record dispatcher for an issue id. (iss-2609202053570475)
- A capture without `--found-at` is still written, and now says on stderr that the record names no location in this checkout (`no_location` in `--json`). (iss-2609231156260287)
- A ledger file the reader skips is named with the reader layer that refused it, and the status board counts skipped records beside its totals (`skipped_count` in `--json`). (iss-2609120452071388)
- A new `link_anchors` lint rule checks each link's `#fragment` against the target page's heading slugs and HTML anchors, armed as a warning in both lint configurations. (iss-303)
- `CONTRIBUTING.md` and `SECURITY.md` live in `.github/`, and the site footer, policy page and lifeboat probe read the community-health files there as the forge does. (iss-2608270540523859)

### Fixed

- The identity gate reads the identity git will actually stamp: `GIT_AUTHOR_*` and `GIT_COMMITTER_*`, then `author.*` and `committer.*`, then `user.*`, including `git -c` overrides, in `ahoy --identity`, the pre-commit guard and the redaction probe, so a repo-local `author.name` or an environment identity can no longer commit past it. (iss-2609261454332615, iss-2609261614268567, iss-2609261614306830, iss-2609261614450166)
- The release receipt gate reads every receipt and the release-gate manifest inside the repository with a size cap, so a committed symlink, at the file or at any directory above it, can no longer satisfy the gate with a forged PROMOTE; the prose-citation baseline and the reading walk refuse a path outside the repository the same way. (iss-2609012037127981, iss-2609261016494611, iss-2609261019593167)
- Every read `abcd lint` makes of repository content is contained and bounded, including the CHANGELOG read out of git, and a test refuses an unguarded read in the lint package. (iss-2608211914592726, iss-2609252145018018, iss-2609261726015043)
- JSON abcd trusts refuses a repeated key, including a case twin such as `VerificationResult` beside `verificationResult`, instead of reading the last one: review receipts, `rules.json`, reading presets, `~/.abcd/credentials.json`, the `ahoy connect` config rewrite, scribe payloads, the implement loop's run state and the artefact declaration. (iss-2609252251311346, iss-2609252251317108, iss-2609260120380520, iss-2609261312108500, iss-2609261036363114, iss-2609281204381700, iss-2609260149249724)
- The OpenAI-compatible provider client no longer leaks the key through a provider's error text written with JSON, HTML or URL escapes, never proxies a call to `LOCALHOST` in any case spelling, and concurrent `ahoy connect` runs no longer lose a key or a provider block. (iss-2609260904163830, iss-2609260958588580, iss-2609260958580553, iss-2609260904161412)
- The secret and identity scanners read escaped spellings: a token or home path beside a JSON escape and a solidus-escaped or Windows home path are findings in the scanner, the privacy and harness-leak lint rules and the caller-home backstop, as their plain spellings are. (iss-2609261647358395, iss-2609261658553101, iss-2609261659041553, iss-2609251639263391, iss-2609251639261103)
- A git remote whose password is percent-encoded in its userinfo is scrubbed before it is stored and caught by the at-rest check, as a plain `user:password` is. (iss-2609020630232658)
- The payload byte scan reads a name, home path or email written as UTF-16 text behind a byte-order mark, past an emoji, or as a PDF hex string, and keeps a short single-word name where a key naming a person (a PDF `/Author`, `dc:creator`) stands just before it. (iss-2609261827066511, iss-2609261909101409, iss-2609261909108726, iss-2609090934372160)
- The private-banlist pre-commit guard, and the copy `ahoy install` scaffolds, also read a staged line's JSON-escaped and percent-encoded spellings, up to three layers, and a single long line decodes in seconds on macOS awk. (iss-2609261909106167, iss-2609280944560197, iss-2609280945018822)
- The scaffolded pre-commit guard refreshes the sources banlist block only when the repository opts in with `git config --local abcd.sourcesBinary`, updates an existing store rather than creating one, and relays the refresh's output instead of discarding it; `source cite-check` states its offset as a byte position in the whole text. (iss-2609252007419997, iss-2609252007422630, iss-2609252007426016, iss-2609252007434356)
- The name gate reaches `.abcd/`, `AGENTS.md`, `CONTRIBUTING.md` and `scripts/`, reads banned names inside fenced code, and refuses rather than skips a file it cannot stat. (iss-279, iss-2609252251320133, iss-2609252251320497)
- Docs lint's `exempt_paths` can excuse a tool-mandated mirror file from `links_resolve`, and the docs and record lint skip what git ignores under each root and say what they pruned. (iss-2609151150180583, iss-2609151952353626)
- `abcd guard` blocks more kill-by-search spellings: `pgrep` output fed to `kill` through a substitution or `xargs`, `pkill` by user or terminal, a dash-word after `timeout`, BSD `xargs -J`, `-R` and `-S`, and a pipe into a brace or paren group, which now feeds every command in the group. (iss-2609251640452031, iss-2609260543090196, iss-2609270028388291, iss-2609270028432249, iss-2609270036259517)
- The rules loader never takes your home directory as a repository root, including a dotfiles-in-home git tree and a case-variant or symlinked `HOME`, and the foreign-owner refusal note and the docs say correctly when a `.abcd/` at the working directory is read. (iss-2609020219198779, iss-2609261753285273, iss-2609261753290536, iss-2609251522588539)
- The capture root resolves a repository git will not answer for instead of falling back to the working directory, and the checkout-root refusal names a `core.worktree` pointing elsewhere as a cause. (iss-2609020224230967, iss-2609260057112155)
- The plugin data directory is trusted only when no one else can write it: a group-writable or foreign-owned directory is refused as a world-writable one is, including where the pinned release tag and the skew notice are read. (iss-2609020630242279, iss-2609260057111315)
- Error messages, hook diagnostics and an installed program's output are masked before they reach the terminal, so an escape sequence or bidi control in an operand, a path or a program's output can no longer rewrite the line. (iss-2609012037438844, iss-2609260221565656, iss-2609261604498137, iss-2609261327506636)
- Machine and text output no longer carries an absolute path under your home: `site`, the lifeboat verbs, `launch ship`, `launch --dry-run`, `launch archive`, the bare board, `memory lint` and the intent audit's emit errors report paths relative to the repository or with the home shown as `~`. (iss-2608291957114882, iss-2609261848326365, iss-2609261848338673, iss-2609261950066257, iss-2609261950077063, iss-2609261954288630, iss-2609261950061900, iss-2609252127428538)
- Every writer of an intent record now holds the intent store's lock across its read and write, including verdict ingest, the review emit, related-issue edges, `intent link`, `capture migrate --apply` and the link repoint after a record moves, so a concurrent edit is kept rather than erased; the ledger-then-intent lock order no longer starves a third writer. (iss-2609261935343851, iss-2609261935407925, iss-2609261935407995, iss-2609261941039204, iss-2609261254247117, iss-2609262143209970, iss-2609262218059995)
- Bundle planning and closing judge the record under the lock: two concurrent plans cannot share one bundle name, `abcd <spc-N>` reads every member of a shared spec, a bundle close pre-flights each destination, `intent plan` keeps a kind a reclassify wrote in the window, `spec close` re-judges the impact stamp, and a refused in-place plan removes the spec it minted. (iss-2609261215159796, iss-2609261215160156, iss-2609261215168271, iss-2609261218301461, iss-2609261218318807, iss-2609261232176189, iss-2609260221563975)
- `abcd embark` writes intent and issue records under the target's store locks and re-classifies every write there, so a record created in the window is a conflict that refuses the whole write. (iss-2609262143265180, iss-2609262218306589)
- The fidelity and consistency review requests carry what the reviewer must return: the scope-condition identities the verdict must dispose, and a verdict or findings shape rendered from the struct the ingest decodes. (iss-2609181121301638, iss-2609181121305984, iss-2609262011046013)
- `abcd intent audit ingest` keeps the record's trailing newline, bounds the review block so link references and a human note below it survive a re-ingest, refuses a verdict citing an id that names no record, and its JSON says what it recorded, a quarantine included with its untested split; a re-emit reports that it rewrote the request. (iss-2609231011136579, iss-2609231036448320, iss-2609251451432601, iss-2609251451434656, iss-2609190337545165, iss-2609190337598356, iss-2608300927241768)
- A failed request write no longer parks an owed stub with no request behind it, and `abcd spec close --help` names the owed review receipt, marker and request the close creates. (iss-2609252127427592, iss-2609202015349672)
- The consistency pass marks its report `dirty: true` with the paths when the corpus differs from the pinned commit, however the request was edited; a failed report write names the issues already filed; a stale-policy refusal names the re-emit; and the consistency and reading ingests refuse prose citing an id that names no record. (iss-2609260926130217, iss-2609260926130480, iss-2609261055135912, iss-2609262104070666, iss-2609261835118276)
- The board's reviews block asks for a re-run only of a review marked `!`, and folds release receipts, which are never re-run, into one line. (iss-2609261121428530)
- Record-lint and abcd's record readers agree: quoting, escapes, Unicode-space keys, indented comments, `schema_version` spellings, a trailing comment after a null, a quoted `impact`, a space before a key's colon, and every record the reader would skip is now a lint finding. (iss-2608300205044566, iss-2608300234598982, iss-2608300244483405, iss-2608301519255156, iss-2609261631132673, iss-2608241347321759, iss-2608261133218490, iss-2609210748122003)
- `record_schema` names a symlinked, non-regular or oversized record and a symlinked bucket as findings, reading nothing behind them, instead of following or silently skipping them. (iss-2608301203521317, iss-2609261133371466, iss-2609261152282753)
- Record writes refuse grounds the site renderer would refuse and a control character in a wontfix reason, and percent-encode hidden runes, before anything is written; record-lint reports a malformed grounds bullet and a bare `---` under a paragraph, which renders as a heading. (iss-2608301646046226, iss-2608301747001641, iss-2608301244450106, iss-2608301206073609, iss-2608221342508878)
- The `spec_lifecycle` rule refuses a planned intent whose only spec is closed and a shipped intent with a spec still open. (iss-2609181121522692)
- The reading floor refuses frontmatter a YAML reader would resolve differently (nested mappings behind any block indicator, an alias used as a key), stays linear on raw heading openers, redacts a CRLF record whose last section is excluded, reads a value of zero-width characters alone as blank, and states an escaped-key refusal as what it is. (iss-2608301237450573, iss-2608301421381157, iss-2608301421382564, iss-2609261900095459, iss-2609251600019863, iss-2608301808197261)
- Reading status lists only runs no ingest has given an outcome and refuses a readings directory linked out of the checkout, and the outstanding report routes an unlistable reading or disposition directory to unsafe with a reason instead of aborting. (iss-2608311621412224, iss-2609261905354450, iss-2608300848049813)
- A provenance restamp beside an out-of-vocabulary origin is refused. (iss-2608300941548519)
- `capture reframe` reads the frame's previous state along first parents across a merge, names the true reason when no earlier state can be fingerprinted, and record-lint blocks a reframe-shaped file outside the reframe store. (iss-2609252243284279, iss-2609252243286219, iss-2609252243290965)
- `scribe ingest` judges each dispositions line on its own whatever its line ending, grants a state only to the item it names, and refuses a readings or run directory linked outside the ledger. (iss-2609261205176571, iss-2609261205178776, iss-2609261205185463)
- A principle's statement is read one way by the lint and the projection: only its **The rule.** paragraph travels, its title is judged too, and every link shape in it is caught. (iss-2609261039132350, iss-2609261039134673, iss-2609261039139464)
- `lab sweep` reads every probe record and fails on a document it cannot read, and `lab preflight` and `ahoy` judge `core.hooksPath` as git expands it. (iss-2609261004260522, iss-2609261004261615, iss-2609261013469387)
- `capture promote` gives a remedy that works: a promotion that lost a race is told which intent won, a promotion without grounds no longer panics on a failed stamp, grounds holding backticks cannot break the quoted command, and an unreadable bucket is reported as itself instead of not found. (iss-258, iss-260, iss-2609251208394294, iss-2609020154474224)
- Capture verbs exit 2 on every refusal of their own input and 1 on a fault, as documented; an unreadable status folder is a fault naming it rather than an unknown id; and an unknown `--source`, `--severity` or `--category` names the flag and the accepted set. (iss-2609260552251398, iss-2609262211082803, iss-2609261241119343, iss-2609261241121312, iss-2608290810037524)
- The filing-time match reports an unreadable `open/` or `resolved/` folder as unread instead of comparing against nothing. (iss-2609261631120364)
- The stray-ledger note no longer names the checkout's own ledger as a stray when the working directory is spelled in a different case on a case-insensitive filesystem. (iss-2609260057123452)
- The memory store reads and writes through one handle opened inside the repository, including the coverage index, a kept original and the lint run log, so a directory swapped for a symlink cannot redirect a write out of the checkout. (iss-2608291814572914, iss-2609252100150846, iss-2609260908572219, iss-2609260948440803)
- The memory page-filename bar refuses secret patterns only, the bare memory board prints its staleness warning with the verb that fixes it, and the lint report renders untrusted text cleaned. (iss-2609090951282192, iss-2609091647582259, iss-2609262148072415)
- The memory, lifeboat and ideate markdown renderers clean every untrusted value once and escape a leading marker correctly, so no value becomes a link definition, a list or live markup, and the audit's review marker counts only on a live line of Audit Notes. (iss-2609020539188868, iss-2609251355497247, iss-2609262237352137, iss-2609262237415400, iss-2609262241109876, iss-2609020529185438)
- The site renderer and the lint follow CommonMark for code: an indented three-backtick fence renders, a backtick run with a backtick in its info string is a code span, and a span closes on a run of the same length through one shared pairer. (iss-2609251600023777, iss-2609262309556167, iss-2609262322244502, iss-2609262350446885)
- `site setup` reads the default branch from the forge and every page of a list, failing closed if a list changes between pages; the site links no `/docs/` without a docs build, forge links name `HEAD` rather than `main`, and `site.yml` finds the site verb under grouped help. (iss-2609260927214634, iss-2609260927217168, iss-2609261241117925, iss-2609260928152365, iss-2609261206437257, iss-2609261241126008, iss-2609260709386741)
- The contributors page shows only Authors of record and Assisted-by trailers, and the Assisted-by total equals the bar sum. (iss-2608231008315498)
- `launch scaffold` lays a named empty build job for the repository to fill instead of abcd's own build, the non-plugin preview honours directory `export-ignore`, the scaffold names a Go toolchain only when `go.mod` exists, and a lockstep path symlinked out of the repository is refused. (iss-2608270559310755, iss-2609260149238314, iss-2609260149240890, iss-2609260149249835)
- `abcd ahoy install` leaves a note naming the file and the reason for every write it could not make, including the dev shim, identity pin, `.gitignore` block, marker block and session store, and its summary names the real correction for a wrong identity pin instead of a re-run that changes nothing. (iss-227, iss-2609260057127611, iss-2609261412505956, iss-2609262032177818, iss-2609260057117878)
- The tool installer no longer offers trufflehog, which abcd never runs; an install step's wait is bounded even when a descendant holds its output; the Homebrew explanation states the network fetch and install analytics; and one CI detector refuses an install on any runner. (iss-2609261447331434, iss-2609261604485703, iss-2609261604492132, iss-2609261604499090)
- A checkout entered through a symlinked path is no longer refused by `ahoy install`'s local-tier check or by `implement receipt`. (iss-2609261108448674, iss-2609261534097255)
- `abcd build <itd-N>` resumes its live run before re-running the pre-start checks, counts a peer it cannot read as holding, reads an Open Questions item marked resolved or deferred as settled, and refuses an unreadable run state in its refusal shape. (iss-2609252047459767, iss-2609252049491342, iss-2609252053576085, iss-2609252055468079)
- The lifeboat verbs, `history reconstruct --out` and `reading assemble --out` prove every directory level of their output path, so a committed symlink above it cannot redirect a write. (iss-2609261232464351, iss-2609262156124513, iss-2609262231500173)
- The inbox refuses a symlinked level at exit 2 naming it, its readers refuse what its writers refuse, a refused inbox prints one line instead of a silent empty count, and `abcd report` names the kept draft on every failure. (iss-2609260552250826, iss-2609261106286306, iss-2609261106287078, iss-2609261106287627, iss-2609260552256401, iss-2609260552256523)
- Staging a transcript locks per session or agent, so a burst of simultaneous sub-agent completions no longer loses transcripts. (iss-2609090828371674)
- A repository or user override of a guardrail domain (COMMITTING, LOAD, PII) names on stderr every bundled recall keyword and rule its list leaves out, so a later bundled upgrade is no longer withheld silently. (iss-174)
- In a source checkout a plugin-root binary that trails the source tip is warned about at session start, and a dev-stamped setup version no longer reports a permanent version transition against every release. (iss-228, iss-2608241115259170)
- `abcd update`'s refusal for a PATH entry it will not replace says where the entry leads and what it examined, and no longer calls a regular file behind a symlink something it is not. (iss-2608230943260391, iss-2609260057117838)
- Refusals point at what works: `abcd abcd <id>` and a host-delegated page such as consult name the right invocation instead of calling the binary stale, a `status` or `show` sub-verb names `abcd <record-id>`, and a missing plugin root is worded one way. (iss-2609200953255336, iss-2609240519471816, iss-2609190337466942, iss-2609260057111298)
- The badge and `abcd mode` name the technical facilitator in the same words. (iss-2609260100396332)
- The persona checks see a `says <Name>,` attribution as well as `said <Name>,`. (iss-2609231715081185)
- Command pages and help match the behaviour: `history list`, `show` and `staged` name the store they may create, `lint site`'s render into `--out` is named as its write, the launch page points at `release.yml`'s verify job, the `disembark` hint names `pack`, the prepare-this-repo boundary says the seeded lint config is committed, and the CLI reference lists `completion` and `help`. (iss-2609260552246303, iss-2609260552247252, iss-2609260552247395, iss-2609260552249742, iss-2609260552254288, iss-304)

## [0.11.0] - 2026-09-26

These notes list what was added and what was fixed; changes to earlier behaviour are not claimed until the composer can see the previous release.

### Added

- **One check, and modes are flags (breaking).** `abcd lint` is the one check and runs every target; `abcd lint docs`, `lint outbound`, `lint site` and `lint identity` run one each. `ahoy`'s modes are the flags `--dry-run`, `--identity` and `--remote`, `abcd --version` prints the version report, and `abcd update --check` runs the release check. What stops working: `abcd docs lint`, `abcd site check`, bare `abcd identity`, `abcd ahoy dry-run`, `ahoy identity-check`, bare `ahoy remote`, `abcd version` and `version --check` now exit 2 naming their successor, and `abcd intent new` is an unknown sub-command (file a draft with `abcd intent "<text>"`). Update scripts, hooks and CI steps to the new spellings; `docs cite` and `site build` are unchanged. (itd-2609212130136102)
- **`abcd --help` reads as a map.** The person's verbs render under five labelled groups (set-up, records, checks, portability, release), and `abcd --help --agent` adds a second block listing the verbs agents and hosts call. Every verb runs the same whichever block lists it, and a test fails when a visible verb declares no group. (itd-146)
- **Every verb's help opens with one sentence** saying what it does, what it writes and when it refuses, identical on the command list, the verb's `--help` and its plugin page; a test walks every visible verb and fails on a missing clause or a difference between the three places. (itd-2609212113220149)
- **`abcd launch ship` runs the full pre-flight gate suite, fail-closed.** On top of the secret and PII scan it adds the identity layer (home-directory paths, real emails, GitHub usernames), marker-block sanity, `plugin.json` and `marketplace.json` validation, a dirty-tree refusal, and the warn-fail documentation and hook-compliance checks, so a finding blocks the publish rather than only appearing in the preview. (itd-65)
- **`abcd launch` renders the exact public payload.** The render applies a default-deny filter and proves `.abcd/` never rides along, diffs the payload against the previously published release (`--baseline <tag>`, or `--fetch-baseline` to read the tag's published archive, verified against its checksums), and smoke-tests every shipped command, skill and hook from the rendered snapshot. (itd-66)
- **`abcd launch scaffold` lands a changelog-driven release gate in a managed repository.** Rolling the changelog into a dated version in a reviewed pull request is the release decision, the gate is armed against the reviewed content commit, and a `workflow_dispatch` rehearsal arms the full gate against a simulated release and publishes nothing, so the first public release does not fail on its own gate. (itd-93)
- **A user-scope rules layer.** Conventions you share across repositories live once in `~/.abcd/rules.json` and inject into every repository abcd manages on that machine, layered between the bundled default domains and each repository's own `.abcd/rules.json`, which still wins. A machine with no user rules file loads the bundled and repository layers alone. (itd-117)
- **abcd's own test lanes check the machine's load first.** `make preflight` (and so the pre-push hook) and the eval harness warn before running when a stray process has used nearly all the CPU it could get (its fair share of the machine as loaded, never more than one core) for over the stray limit (30 minutes by default), or the load is far beyond the cores: your own strays by name, pid, age and CPU share with how to stop them, other accounts' only as a count and a total share. The run carries on; inside an autonomous run the warning also lands in the run log. Limits are per machine, in a settings file under `~/.abcd/`. (itd-2609231434459890)
- **A bare `abcd` on an interactive terminal opens with a banner:** the a-b-c-d signal-flag hoist in half-block colour, the version beside it and the tagline beneath, above the unchanged status board. Piped output, CI logs and hook context carry no banner and no escape byte, a source build says `abcd (dev build)`, and `--no-color` renders it without colour. (itd-112)
- **`abcd intent condition` dispositions a scope condition from a reading run.** `abcd intent condition <itd-N> <cond-id> --disposition <survived|narrowed|falsified|untested> --occasioned-by <rdi-N|itd-N> --grounds "<why>"` writes a dated disposition against a shipped intent, keyed to the condition's stamped identity and joined to the reading item or shipped intent that occasioned it, with the narrowing stated where the value is narrowed. It refuses a value outside the enum, an occasion that does not resolve, thin grounds, and an intent not in `shipped/`. (itd-2609020625405251)
- **Every surface chapter carries a sub-verb table**, naming each sub-verb's bucket (lint, review, audit or gate) and whether it exists, and `surface_coverage` checks every row against the binary's command tree both ways: a sub-verb that ships without a row, or a row claiming an unregistered sub-verb, fails the build. (itd-122)
- **The shell guard blocks a kill by pattern or name.** `pkill` with a pattern (including `pkill -f`) and `killall` with a name block under `pkill-by-pattern` and `killall-by-name`, naming the way past: kill the pid you recorded or your own process group. `pkill -g` and `pkill -P` stay allowed through a new `min_operands` pattern field. A kill whose pid list comes from a pattern search inside a substitution is not covered. (iss-2609240646538696)
- **The shell guard expands brace groups instead of refusing them.** `mkdir -p foo/{a,b}`, `cp x{,.bak}` and `rm -rf dir{1..9}` are checked word by word: an everyday group is allowed, a group that expands to a hazard blocks under that hazard's entry, and a group producing more than 4096 words or 1 MiB per command line is refused. (iss-2608282026038930)
- **The shell guard warns on a bare `git stash` in a clone with several worktrees**, where the stash stack is shared: a stash or push without a message, and a pop or apply without an entry, warn under `git-stash-shared-stack` only when `git worktree list` reports more than one non-bare worktree. (iss-2609190338340796)

### Fixed

- The shell guard matches an abbreviated git long option: a unique prefix of `--no-verify`, `--force-with-lease` or `--force-if-includes`, which git runs as the full flag, now blocks as the full flag does. (iss-2609251640354925)
- The no-verify blockers catch the same bypass spelled as configuration: a `git commit` or `git push` that points `core.hooksPath` elsewhere through `-c`, `--config-env` or the `GIT_CONFIG` environment now blocks. (iss-2609251640464212)
- A shell reading its script from a pipe, a here-document, a here-string, `/dev/stdin` or `/dev/fd/0` behind a pipe, or a process substitution (for a shell or `source`) is refused under `interpreter-reads-stream`, so a blocked command piped as text into `sh` or `bash -s` no longer runs unchecked. (iss-2609251640462464, iss-2609252020505990)
- A blocker flag written after a command substitution or a process substitution is still read as the enclosing command's argument: `cd s && rm $(true) -rf *` and `git push >(cat) --force origin main` now block. (iss-148, iss-2608221126066631)
- The shell guard follows a command substitution inside double quotes, the idiomatic spelling (`echo "$(gh repo delete owner/repo)"` now blocks), eight levels deep; a flag glued beside an empty quoted substitution is read as the flag; past the depth, or where the quoted text does not tokenize, the command blocks under `substitution-unread`; and a double-quoted `${…}` holding quotes of its own parses as bash parses it instead of blocking as unparsable. (iss-2609251144159533, iss-2609251640353993, iss-2609251640353405, iss-2609252214217550)
- An unquoted here-document body is read as bash expands it: each command substitution in it (dollar-paren, backtick, or inside an arithmetic expansion) is checked as a command of the redirecting chain, a line ending in an odd number of backslashes joins the next before the delimiter compare, and inside backticks bash's backslash pre-pass is applied before the text is followed. (iss-2609252120204766, iss-2609252214137586, iss-2609260115287911)
- A fixed-output `cat` of a literal here-document is read as its document's text: as the payload of `sh -c`, `bash -c`, `eval`, `su -c` or `env -S`, as the words bash splits it into in command position, in its backtick spelling, and glued to other text; a payload nested past the two execute-a-string layers the guard follows is blocked, and a line that assigns `IFS` before an unquoted fixed output is refused under `ifs-split-unread`. (iss-2609252214215409, iss-2609252305404421, iss-2609252310310823, iss-2609260115380561, iss-2609260115387303)
- ANSI-C strings are read as bash reads them: the string ends at its first decoded NUL, so the guard's internal substitution mark cannot be forged, and the closing quote is found before escapes are decoded, so a string ending in `\c` no longer swallows it. A line the guard cannot split now blocks as `command-unparsable` instead of failing open in the hook. (iss-2609252020432185, iss-2609252120212508)
- An option word the guard cannot know (a dash glued to a command substitution, or a substitution inside a `${…}` default) is read every way it could run, as a stand-alone flag, a flag taking a value, and a shell's `-c` or a verb's payload flag, so a hazard behind `sudo`, `env`, `xargs`, `su -c` or `git` through such a word is blocked; behind `timeout`, a dash-glued word with no duration after it (`timeout --$(…) pkill …`) is warned as an unrecognised launcher rather than blocked. (iss-2609252020507464, iss-2609252120211621)
- The kill-by-pattern and kill-by-name blockers fire when the pattern arrives through a command substitution, and a block that fires only because a program's name is a substitution is reported as `program-name-unknown` with its way past (spell the program's name) rather than under an unrelated entry's lesson. (iss-2609251640353017, iss-2609252120212639)
- The rm-after-cd blocker treats `pushd` and `popd` as directory changes, so a recursive forced delete chained after either blocks as it does after `cd`. (iss-2609251640464735)
- A git alias declared inside a bang alias's body is now resolved and its rewrite checked, two levels deep; an alias nested past that budget blocks under `git-config-rewrite-unread`. (iss-2609020348038749)
- An uncommitted edit to `.abcd/guard.json` that switches the guard off or changes a blocker's tier or pattern no longer takes effect: the committed registry stays in force until the edit is in HEAD, the hook says so, and `abcd guard check` exits 2. Where git cannot confirm HEAD, the edit is refused. (iss-147)
- The `local_username` detector no longer reports a generic account name (a built-in list of CI, image and role accounts, or a one- or two-letter name) as a bare word, so `abcd launch --dry-run` stops hard-failing a clean tree on documented flag text and captures keep an ordinary word that happens to be the account name. The name is still reported where an account stands: after a home root or a tilde, and in an address or login. (iss-236, iss-2609061504302157)
- A login in a URL's userinfo (`https://LOGIN@host/`, with or without a password) is reported as `local_username` rather than suppressed with the rest of the URL. (iss-2609251549447970)
- `home_path_other` catches another person's home path nested under a longer absolute path (`/Volumes/Backup/Users/<name>/x`), inside a `file://` URL, and in any letter case (`/USERS/…`, `/Home/…`), so memory, history and capture redact it. (iss-2608291915432717, iss-324, iss-2609251544556874)
- Under `HOME=/root` (containers, CI as root), a `/root` segment deeper inside a URL path is no longer rewritten or reported as your home directory; only a home at the URL's path root is swept. (iss-2608292005445725)
- Private-key redaction covers more renderings of a PEM body: log-prefixed, CSV, per-line XML, trailing-comment and source-concatenation lines, one-line JSON arrays (also inside an escaped string), `<br>` and newline-entity joins, doubly escaped newlines, a block longer than the line cap, a lower-cased armour, and the RFC 4716 four-dash armour. (iss-2609020127210042, iss-2609251553082721)
- The capture redactor no longer masks the owner of the repository's own `owner/repo` slug; the owner alone, or as another repository's owner, is still masked. (iss-2608270645473170)
- The hostname rules stop flagging prose: a hyphenated slug ending in a device word (`migrating-to-the-nas`) is written as authored when it carries an English function word, and the `net_lan_hostname` and `net_device_hostname` suggestions name the exact accepted persona shape, `<persona>-<noun>` in lower case with no possessive. (iss-2609240646532741, iss-2609190338409222)
- The scanner's cost on match-dense lines is linear again: behind a network match only the secret patterns are sought, which removes duplicate IPv6 findings and cut a network-dense benchmark from 679 ms to 75 ms, and the per-match helpers that re-read the whole line are bounded, each bound failing toward keeping the finding. (iss-195, iss-2609251535277823)
- The launch payload scan bounds memory: a text file over the scan limit is reported as unscanned with its reason, `.gitignore` takes the full text rules, and findings past the cap are counted in `findings_omitted` while `hard_fails` still counts every one. (iss-2608291849371769)
- The release tag waits on the verify gate: `release.yml`'s tag job runs only after verify passes on the auto-release path, in abcd's workflows and both scaffold profiles, so a refused release leaves no tag and the version free; and auto-release refuses to rebuild a hand-pushed tag whose verify failed, naming the re-cut, while a failed publish still heals. (iss-2608231226347380, iss-2609251125599536)
- The release job's semantic receipt gate binds its receipts to the release being published: the derived content commit must carry the released tree's newest dated CHANGELOG version, so an earlier release's receipts no longer admit an unreviewed one; a tree with no CHANGELOG, no dated heading or a pre-release heading the reader cannot parse is refused; candidates are filtered by version before the nearest is taken; receipts directories must be named by a full 40- or 64-digit sha; and a scaffolded profile refuses a pushed tag that is not the tree's dated version. (iss-2609251755386183, iss-2609251939461459, iss-2609251939468296, iss-2609251939460232, iss-2609251939466588, iss-2609251945586202)
- `release.yml` and the scaffold template shape-check the tag as `vX.Y.Z` before the build, so a tag carrying a quote can no longer splice a shell command into `make build`. (iss-2608261041218890)
- The documentation citation gate is armed where a release is gated: the release workflow's verify job runs the docs lint with `--release-gate`, so a citation past its threshold blocks the release, while CI and `make docs-lint` keep the commit-time warning. (iss-2609091801085579)
- The launch command page and the release protocol text describe the receipt gate where it runs: in `release.yml`'s verify job, before the tag on the auto-release path, with the content commit derived from the receipts directory, and the release publishing from the tagged merge. (iss-2609251751298408, iss-2609251939476304)
- `abcd changelog` and `abcd launch ship` resolve the checkout root before the cut: from a subdirectory they read the same cut instead of an empty one with exit 0, and outside a checkout the refusal names the missing checkout instead of `exit status 128`. (iss-2609251713073532)
- The payload parity diff no longer reads a checkout missing the previous release's tag as a first launch: a tagless, shallow or stale clone whose CHANGELOG dates a newer release than its tags refuses, naming that release and the remedies (fetch the tags, `--fetch-baseline`, or `--baseline <tag>`). (iss-2609251902439938, iss-2609252001486609)
- `abcd launch --fetch-baseline` no longer unsets the proxy and CA environment for the whole process: the fetcher ignores those overrides for its own client only, and the report and a failed fetch's refusal name every override that was set. (iss-2609251902444497)
- The launch preview's retention plan refuses with its reason when the release-tag listing fails or the checkout is shallow, instead of planning from a partial tag set. (iss-194, iss-2609251238184553)
- The launch change-narration gate refuses genuine narration and passes present-state prose: `previously … now` is caught within a sentence and across a sentence end, a genuine `no longer`, `used to` or `renamed` hard-fails, while a participle `used to`, a relative or subordinate-clause `no longer` (`Retry until the error no longer appears.`) and a present-tense rename pass; the finding names the docs-lint escape. (iss-2609251827286563, iss-2609251940304726, iss-2609252045147575, iss-2609252045148890)
- The launch content gates no longer drop a document that opens with a `---` horizontal rule: a leading block is skipped as frontmatter only when it closes and reads as YAML. (iss-2609251827296447, iss-2609251940383450)
- A hooks config that is present but does not parse is now a finding of the launch hook-compliance row and a refusal of the install smoke, instead of passing as `ran, 0 concern(s)`. (iss-2609251827104081)
- The deep installability smoke accepts legal frontmatter (plain multi-line scalars, quoted and non-ASCII keys, and a block closed by the YAML document end `...`), so a page written in those shapes does not make `abcd launch ship` refuse. (iss-2609251902438821)
- The payload render refuses a dirty tree unless its caller opts out: `abcd launch archive` without `--verify` refuses an uncommitted change (exit 2) and its help says so, and the render-path documentation row reports `not_measured` instead of claiming no docs-lint config. (iss-2609251827294854, iss-2609251940377887)
- The plain `abcd launch --dry-run` render prints every gate row whose status is not `ran`, with its name, status and detail, not only the citation and receipt rows. (iss-2609251827290265)
- `abcd launch --dry-run` in a repository with no `.abcd/config/launch-payload.json` says the repository declares no launch payload and names the release path it does have, instead of a raw missing-include error. (iss-2608270559313719)
- `abcd spec close`, `abcd intent plan`, `abcd capture resolve` and `abcd capture wontfix` repoint every relative link that named the moved record's old path, closed specs included, and report each rewrite, so a successful move no longer leaves the tree failing `links_resolve`. (iss-2608311127491949, iss-2609091732329046, iss-2609250846525896)
- record-lint's `links_resolve` no longer reads a Markdown link inside an inline code span (`Get[T] (s, key)`), and a backslash-escaped backtick no longer hides a real broken link. (iss-2609250915305413, iss-2609251004336500)
- Fences and HTML comments are read by one CommonMark rule across the site, lint, ahoy, surface and memory readers: tilde fences, a longer fence quoting a shorter one, and commented headings no longer produce phantom sections, masked prose, missed findings or a mis-credited CLI reference; the site renderer refuses a fence it cannot render; a multi-line leading comment is no longer read as a record's title; and `abcd ahoy` places its marker block after the real H1 and refuses a file whose block would land inside an unclosed fence or comment. (iss-2609250955051598, iss-2609250955209513, iss-2609250955219864, iss-2609251044055902, iss-2609251045302499, iss-2609251514129841, iss-2609251517210637, iss-2609251518418878, iss-2609251522453961)
- The cold-reading exclusion floor no longer lets an excluded section travel in the bundle: its verifier reads headings independently of the redactor, and it refuses an excluded heading inside a fence both misread, behind a fence an HTML block swallows, behind a byte-order mark or a lone carriage return, or nested in a list item, blockquote or indent. (iss-2609250955207041, iss-2609251503459090, iss-2609251507443137, iss-2609251509209801)
- itd-199's three scope-condition identity markers are read as identities, so `abcd intent condition` reports each with its verdict disposition and can re-disposition them. (iss-2609250947113245)
- Writing into an intent's Audit Notes section leaves one blank line under the heading, not two. (iss-2609251053005833)
- Graveyard findings carry the binary's cap, shadow and truncation notices in a typed field, and every record-drawn graveyard string passes the shared prose cleaner, so crafted text cannot forge an omission notice. (iss-2608270926037088)
- The probe's truncation note names the bound that fired (the whole-walk cap, pruned depth, or an oversized directory) instead of always saying the rest of the tree was not walked. (iss-133)
- abcd's pre-push hook no longer runs the preflight while the push's connection is open: `make preflight` mints a receipt for HEAD only when the working tree matched HEAD at its start and end, and the hook refuses in milliseconds a push whose new commit has none, so a push can no longer report success while pushing nothing, and a partial commit fails locally rather than in CI. (iss-2608210738378295, iss-2608290810036869)
- abcd's own repository refuses a live session URL or a tool attribution footer in a commit or merge message before the commit exists: its committed `commit-msg` hook runs `abcd lint outbound` and fails closed when it cannot run. The managed-repository form of the hook is not part of this release. (iss-2609061438431625)
- abcd's own pre-commit name guard carries the scaffolded template's hardening (shell builtins pinned against inherited functions, a submodule path scanned, control bytes scrubbed from refusals), its pre-merge-commit hook carries the builtin pin, and the name guard prints one line naming every store it read instead of a notice per store per phase. (iss-2609250850380420, iss-2609181122202952)
- Help sentences match behaviour: the seven family parents (ideate, disembark, embark, history, guard, docs, implement) name their family's work and write discipline, `abcd implement load` names its unknown `--site` refusal, `abcd changelog` says it refuses outside a checkout, and the stale-surface refusal names each command whose sentence changed. (iss-2609251707308289, iss-2609251707302419, iss-2609251707308675, iss-2609251707317274)
- A mutually exclusive flag pair (`abcd ahoy --dry-run --identity`, `abcd update --check --yes`, `abcd site build --preview --version`) refuses as a usage error with exit 2, not exit 1. (iss-2609251734057081)
- The CLI reference no longer gives `abcd ahoy remote` and `abcd identity` a Usage line of their refusing bare form; it names the sub-verb form and the successor. (iss-2609251734069878)
- The load check's stray rule judges a process against its fair share of the machine as loaded rather than a fixed 0.9 of a core, so many long-running busy loops on an oversubscribed machine now warn. (iss-2609231947544298)
- Directory walks in probe and embark open each directory with no-follow and directory-only flags, so a directory swapped for a FIFO or device is refused instead of blocking the walk. (iss-337)
- Reading a home-scoped declaration (`~/.abcd/rules.json`, trusted-roots, path-entry and their kin) confirms the opened file is the one whose owner and permissions were checked, refusing a file swapped in between. (iss-2609251537550065)

## [0.10.0] - 2026-09-24

These notes list what was added and what was fixed; changes to earlier behaviour are not claimed until the composer can see the previous release.

### Added

- **A change that says it delivers an intent must ship it.** A commit trailer `Delivers: itd-N` is checked at merge beside `Resolves: iss-N` (RS005, run by `lint-issues` and in CI): the change is refused unless the intent enters `shipped/` in the same change, and the refusal names every intent left planned, every spec still open that names it, and the `abcd spec close <spc-N>` that clears it, in the same shape and exit code as the issue rule. What stops working: a change carrying the trailer with its intent still planned no longer merges, and a near-miss spelling such as `Delivers: spc-7` is refused rather than passed over; close the spec in the change or drop the trailer. A change that declares no delivery is refused nothing, so the intents already planned with open specs are untouched. (itd-2609111003026787, iss-2609091642508005)
- **The issue ledger's promote join is two-sided, under new names.** `abcd capture promote` writes `related_issues` on the intent and `related_intents` on the issue, and `abcd intent audit --issue-drift` reports a join that is broken on either side. What stops working: the back-links `promoted_from` (on an intent) and `promoted_to` (on an issue) are retired in the files and the JSON output; nothing reads them, and a record still carrying `promoted_to` is refused. A managed repository runs `abcd capture migrate --apply` once to rewrite them (without `--apply` it only reports). (itd-4, iss-2609231553391212)
- **Every feature release arrives with its own release page.** `launch ship` writes `RELEASE.md` at the repository root from the press releases of the user-facing intents that shipped in the cut: headlines told as prose, the rest listed by title, and persona quotes carried word for word and checked against their source. The outgoing page moves to `.abcd/development/releases/<version>.md`, and the page, the archive move and the dated changelog section land together or not at all. The composer's payload is refused whole on an unknown field, an oversize body, a malformed id, an id outside the set, a heading or fence, or a quote that is not verbatim, and the read-only preview lists the intents a cut's page is composed from. A cut of fixes alone leaves `RELEASE.md` as it is and says why. (itd-2609231013154443)
- **A session sees the records its peers hold before it mints or fixes one.** `abcd peers` (with `--json`) lists, read-only, the issues and intent drafts that sibling worktrees and local branches hold and this tree does not, uncommitted captures included, with home paths redacted. `capture resolve`, `abcd <record-id>` and `intent audit` name the peer's branch, path and folder instead of answering not found, and the status board carries one line when a peer holds something. A peer whose branch is merged or whose worktree is gone is skipped and counted, and a peer whose ledger holds one id in two status folders is marked unread with the remedy. (itd-2609091416295622)
- **A managed repository reports back to abcd.** `abcd report --template` prints an abcd-issued template to fill and writes nothing, and `abcd report [<file>]` validates a filled one and files it into an inbox in the user account, never into either repository's tree. abcd's session start says in one line how many reports wait and from how many repositories, and the status board carries the same row. `abcd inbox` lists them newest first naming the sender, `abcd inbox show <id>` renders one, and nothing is filed until `abcd inbox promote <id>` files it as a capture carrying the sender's root-commit key and a generic description in place of its name (a name that is a common word or three letters or fewer stays in the prose as a word). An abcd defect found while working in another repository has a home without routing it by hand. A report in a template version abcd does not know is listed as unreadable, naming the version. (itd-2609221656361680, iss-89)
- **Two sessions can share one autonomous run.** `abcd implement join` adds a second session without the first waiting on it; `mode` opens a window in one of three division modes (a claim per record, whole batches per session, or one session building while the other reviews and lands); `claim` takes a record exclusively under a lease that lapses, and holds the second session to one live claim at a time; and `check` refuses the second session a release step, a lane in a split-roles window, or a lane whose declared paths reach the reading corpus. `log` records the run's events, and `report` derives from the log, per mode, the lanes landed, wall clock, collisions, backoffs and agent minutes. The agent ceiling each session declares is recorded and reported, not enforced. (itd-2609221656373558)
- **Type the id, get your next move.** `abcd <id>` for an `iss-N`, `itd-N`, `spc-N` or `adr-N` finds the record in any status folder and renders, read-only, what it is, its key fields and links, and the next verb its lifecycle calls for; `--json` carries the same facts, and an id of that shape that no store holds exits non-zero with a diagnostic. (itd-121)
- **The brief's surface chapters carry a generated appendix.** Each surface chapter in the design record ends, under a marker, in a block listing the verb's flags and sub-verbs, derived from the same command tree as the CLI reference; a drift test fails naming the chapter when a flag or sub-verb changes and the block is not regenerated, and a check refuses a flag or sub-verb stated in the prose above the marker. `surface_coverage` names itself as the row-level presence check over the surfaces index. (itd-147)
- **abcd speaks one word for a specced block of work: `spec`.** The glossary resolves the concept to its `spec` term with `epic` only as a forbidden synonym, abcd-owned surfaces and prose say `spec`, and the `GL002` lint reports `epic` as a noun in any abcd-owned intent or doc. (itd-43)
- **Every abcd release publishes a pinned, version-stamped plugin archive.** `launch ship` renders `abcd-plugin-vX.Y.Z.zip` reproducibly from its tree and pins its release URL and sha256 in the plugin marketplace catalog; the release workflow re-renders it from the tagged commit with `launch archive --verify`, refuses a digest mismatch, and uploads it checksummed and attested with the binaries, so a plugin update installs exactly the cut release, verified against the pinned digest. A repository writes the pin only when its version-location contract declares `publishes_plugin_archive: true`. (iss-2609230733497536)
- `abcd intent plan <itd-N> --impact <additive|breaking|fix>` stamps the impact judgement onto an intent when the planning interview settles it, through the validator the close applies; a value that disagrees with one already recorded is refused before anything moves, and one that agrees is a no-op. (iss-2609170726457256)
- `abcd intent hold <itd-N> --reason "<text>"` records a hold as the frontmatter key `held`, and `abcd intent unhold <itd-N>` lifts it; `intent plan` refuses a held draft or planned record naming the reason and the lift, `abcd <itd-N>` reports the hold as the next move, and record-lint reports a held value in a shape no verb writes. (iss-2609200830076665)
- `abcd capture link <iss-N> --blocked-by <iss-M,...>` writes the `blocked_by` edge after capture, in any status folder, through the validator the capture flag runs, and `--unblock` removes it; the refusal for an absent target and the flag help on both verbs name where the field is documented. (iss-2609200951237670)
- A bundled `LOAD` rule domain carries three rules for any test or experiment that spawns background load in a managed repository: its children run as one owned process group killed together, clean is proven by what is actually running rather than by a pid file having been read, and a live development machine needs explicit consent and a cap below the core count. (iss-2609210828122412)
- The guard hook reads a host-supplied per-call working directory (`tool_input.workdir`), resolves it against the session directory, and checks the command against the registry of the repository it runs in as well as the session's, keeping the stricter verdict; a malformed working directory is refused with the blocking status. No adapter abcd bundles sends the field, so the path is reached only by a host that does. (iss-2609212142557657)

### Fixed

- **`abcd ahoy install` with default options writes no abcd-naming block into a repository's conventions files.** The docs target defaults to `skip`, so neither `CLAUDE.md` nor `AGENTS.md` gains the rule-loader block unless the project names `claude_md`, `agents_md` or both, and the adopted repository still classifies as managed on its registry entry; the dry run with an unset target no longer promises a block. The name-guard hooks and the `.gitignore` fence the install commits keep their abcd markers, the one sanctioned mention of abcd in an adopted repository. (iss-2609110944498549)
- **`abcd docs lint` says when nothing was checked.** With no rule armed, or roots holding no markdown document, it reports that nothing was checked (`checks: 0` in `--json`) and warns on stderr, still exiting 0, instead of printing a clean finding count. The docs-lint config an install scaffolds arms abcd's Writing-Guide `present_tense` and spelling families and the `links_resolve`, `harness_leak` and `stray_root_docs` rules, leaves banned names empty and the harness family to the repository, and seeds the em-dash-in-list-item token at the severity the adopter chooses, warning under an unattended install. (iss-2609150805167646)
- `abcd capture` refuses a `--found-at` that names a repo-relative path absent from the checkout, or one leaving it, before the ledger is touched; a conceptual location or an absent value is written as given. (iss-2609120511058115)
- `abcd <iss-N>` for a record whose file is in the ledger but skipped on read, such as one still carrying the retired `promoted_to`, names the file and the reason it was skipped, with the `abcd capture migrate --apply` remedy, instead of answering not found. (iss-2609240200426413)
- `abcd update` treats a PATH pin into a superseded plugin-cache version as abcd's own rather than foreign: it refuses naming the version the pin points at and the remedy `abcd ahoy install`, detection raises a resolvable `symlink.superseded` gap, and `ahoy install` rewrites the pin at the current release. A link beside a source checkout stays foreign. (iss-2609161805447092)
- `abcd intent "<text>"` seeds the draft's Press Release section with the quoted text and takes the title from the text's first sentence, cut at the slug cap; `--title` overrides it, and Why This Matters carries a prompt rather than the text repeated. (iss-2609170726360399)
- A record slug for a capture, an intent or a decision is capped between words at the sixty-character limit, so it never ends in a token its text did not contain: `ac-10` no longer lands as `ac-1`. (iss-2609211735419853)
- `abcd reading assemble` redraws a run id whose default output directory already exists, up to eight draws before a refusal naming the id, so two assemblies in the same second no longer refuse the second; a non-empty `--out` the operator names still refuses. (iss-2609211414208891)
- `origin: researcher-authored` names the route, text written directly rather than derived from another record, and asserts nothing about who invoked the command; the code comments, the capture command page and the records that read it as a claim about who ran the verb now agree. (iss-2609120505141653)
- Home-path redaction in rendered output and CLI errors redacts a root only where it starts a path, and redacts both the environment's and the symlink-resolved spelling of the home directory, so a home inside a longer path is left intact instead of rendered with a prefix stranded before the tilde. (iss-2609230641546141)
- The read-side memory lint (MR001) judges every page name, each page file's and each registry back-link's, orphans included, by the write side's own filename rule, so a store written before the write boundary refused such names reports a page name that embeds a secret token. (iss-2609090642035097)
- The memory lint judges a page back-link in the sources registry by the page-name rule alone, as the write side does, so an ordinary prose-shaped page name no longer draws an MR001 hostname-residue blocker. (iss-2609230851376499)
- The memory lint's `report.md` passes the store path and each finding's file, message and suggestion through the same sanitiser as the terminal render, so a `pii.json` pattern name carried by the degraded-scanner MR001 message reaches the file masked. (iss-2609020239068243)
- A memory page that opens with a byte-order mark parses with its frontmatter in every memory reader, as it does in record-lint. (iss-2608291814565781)
- The intent command page states that `abcd intent ready --grounds` records grounds on a draft or a planned intent alike, and refuses them on a shipped or superseded one. (iss-2609181020519987)

## [0.9.0] - 2026-09-15

These notes list what was added and what was fixed; changes to earlier behaviour are not claimed until the composer can see the previous release.

### Added

- **Every sub-agent a session spawns leaves the same redacted record its main thread does.** A sub-agent transcript is staged when the agent stops, at any nesting depth, and stored through the same fail-closed redaction a session transcript already had, with the spawning session, the agent, its type and its depth carried in explicit record fields rather than a hand-made composite identifier. (itd-2609090559376002, iss-2609081917287384)
- **`abcd history ingest --into <repo>` recovers transcripts already on disk into the repository that owns them**, redacted under that repository's own rules: the destination is an operand with no default, a transcript whose owner cannot be established is skipped and named rather than filed by guess, and `abcd history migrate` repairs the records filed under a composite session id. (itd-2609091718566731)
- **`abcd history reconstruct <session-id>` renders one whole session — the main thread and every sub-agent it spawned — as a single self-contained artefact**, beside a telemetry file reporting span, turns, tokens, tool calls, models and agent types per session and per agent, and stating its own gaps. (itd-2609091718595846)
- `abcd history list --session <id>` returns a session's whole set, main thread first, and the human listing and `history show` carry the agent, its type, its parent and its depth, so a session's sub-agents are reachable from the session identifier without filtering machine-readable output by hand. (iss-2609091915475296)
- Staged raw transcripts stop living indefinitely: a small drain runs while a session is live, an overdue entry sorts to the front of every drain and is named in the notices, a session start surveys every repository in the store for a backlog, and a transcript that redaction deterministically refuses is quarantined with its reason instead of being re-read on every pass. (iss-2609090722466403)
- **A managed repository shows it is managed, and says whose answer the agent loop is waiting on.** `abcd statusline` leads the host's status line with one badge in three states — abcd is here and nobody is waiting, waiting on the facilitator, waiting on the product thinker — `abcd mode` sets the state, the install step offers and wires the line as its own consent category, and an unmanaged repository shows nothing. (itd-200, iss-168, iss-2608210934566225)
- **An intent owns one or more specs, and ships when its last spec closes.** `abcd spec close --remainder <slug>` mints the follow-on spec against the same intent, which stays planned. What stops working: closing a spec no longer ships its intent on its own, so a partially delivered intent reaches `shipped/` only at the close after which no open spec names it, and `--impact` is accepted at that close alone. (iss-2609100508566552)
- **A refusal in machine-readable mode answers on standard output**, in an envelope that announces itself with a top-level key no success envelope carries and states the exit status inside the document, so a consumer that merges the two streams can still tell a refusal from a result. What stops working: two verbs that render and then fail now put two documents on standard output where they put one on each stream, the refusal always last, so a consumer assuming exactly one document there must read to the end. (iss-2609100519128005)
- A refused flag value names the set it would have accepted: all three closed enumerations render their accepted values from the one schema when they refuse, and two of the three flags gained that set in their help as the third always had. (iss-2609100519128005)
- A commit message, pull-request title or pull-request body naming an `iss-N` must declare `Resolves:` or `Refs:` — RS004 refuses one that does not — and `abcd capture mentions` lists, read-only, the open issues named by default-branch history with no resolution behind them. (iss-2609100507421759)
- A record id written in a record's prose must name a record that exists: `record-lint` refuses an id that resolves to nothing, with a line-scoped illustrative or forward-looking marker as the escape and an id-keyed baseline carrying the corpus that predates the gate. (iss-2609100518527863)
- `abcd lint outbound` judges one piece of outbound text — a commit message, a pull-request body, a release note — against the outbound policy, refusing a live agent-session URL or a tool's attribution footer and masking the matched span in its report; it reports and refuses without rewriting the text, and is what CI runs over every commit message in a pull request's range and over the body. (iss-2609152131205316)

### Fixed

- **GHSA-4q78-ccfv-f374**: a plugin cache the environment names is promoted to the owned copy on PATH only when a home-scoped attestation — written by the bootstrap after authenticating the cache against the published release manifest — names that directory and the artefact hashes to the attested value; an absent or mismatching attestation is refused loudly and the install degrades to the pinned symlink. (iss-2609012039102770)
- The declaration naming which binary the hook shims may execute is honoured only when this session owns it and nobody else can write it: a symlinked, group- or world-writable, or foreign-owned record is ignored by the readers and by all five shims, which take their existing loud refusal instead of executing a binary another local account chose. (iss-2609091927085132)
- A reverse-DNS identifier or module path whose first component happens to equal the account name survives capture intact: a bare-username match is suppressed only where it is a whole component of a dotted run of at least three, while a bare mention, a two-part filename and an email local part still redact. (iss-2609100505142469)
- Identity redaction rewrites exactly the byte spans the detector flagged, so a line carrying both a genuine mention and a lookalike keeps the lookalike byte for byte instead of having it masked as well. (iss-2609120446083912)
- A transcript ingest refuses a destination whose repository root and store key name two different repositories, so one repository's redaction configuration can never govern another's corpus; a root whose own root commit does not resolve refuses rather than passes. (iss-2609091911060345)
- Nothing quoted from a session can begin a line of the reconstruction artefact: every scalar written outside a fence goes through one line cleaner, is placed in a code span whose delimiter outruns any backtick inside it, and is pipe-escaped in the timeline table, so the document's structure is the document's own. (iss-2609091913570877)
- The refusals that protect a write from a degraded secret scanner are armed by tests rather than merely present: transcript capture, the composite-id repair and the memory store's write side each prove they refuse instead of storing under weakened redaction, and the sweep armed every other such site bar the two that are report-only by design. (iss-2609091915350221)
- A sub-agent transcript is placed by its session before its own recorded directory, so an agent whose isolated worktree was removed when it stopped is filed under the repository that owns it instead of being orphaned. (iss-2609090723023943)
- Transcript telemetry counts one usage per response rather than per transcript line, so a response written as several content blocks is counted once instead of inflating a session's reported cost by a factor that varies from session to session. (iss-2609090723027424)
- The privacy-hygiene lint stops firing on the two shapes the conventions themselves mandate — a persona home path from the committed registry, and anything beneath a shared system root — while a non-roster username, a persona used as a prefix or suffix, a lookalike directory, a traversal escape and the committing user's own name all still fail. (iss-2609100505145554)
- Deleting a blocking finding no longer clears the release gate: a record the anchor held open and that is absent from the whole ledger at HEAD refuses the cut by name and grade, while a resolution, a wontfix, a re-slug and a standing deferral each go on clearing it. (iss-2609091143455568)
- An id claimed by more than one record file is refused by every read of the ledger, naming both paths, so a merge that leaves a record in two status folders can no longer read as open and resolved at the same time. (iss-2609100507430423)
- A link on PATH that resolves to nothing is cleared by the install step instead of walling it for ever, while a link that resolves to a file is somebody's working install and is still refused untouched. (iss-2609100506256636)
- A repository whose artefact is not a plugin can use the release flow: an absent plugin manifest reads as absence rather than an unreadable payload, so the derived changelog, the payload scan and the release gates run, while a manifest that is present and unreadable or malformed still refuses. (iss-2609100506255436)
- An intent-fidelity request carries host-computed rubric and prompt hashes and the ingest verifies them rather than shape-checking them, so an audit note can no longer record provenance the host never issued; a hash the host did not issue is refused outright and the owed review stays open. (iss-2609100505140261)
- `abcd spec close --impact` stamps the product impact on an intent that declares none, validates one already recorded at the same bar and refuses a flag that disagrees with the record, so the missing field is answered in the same command instead of sending the operator back to edit frontmatter by hand. (iss-2609100518522943)
- A mistyped `intent` sub-verb is refused with the registered sub-verbs named and nothing created, instead of being filed as a draft intent: a whitespace-free token followed by a record id is judged a subcommand call, while genuine prose of two or more words still files. (iss-2609100508562701)
- `abcd decide` mints a decision record through the same collision-proof allocator every other record family uses, so a repository whose own records tell an author to run it can be followed literally instead of hand-minting an ADR by copying a neighbouring file's shape. (iss-2609100507432904)
- The ledger's human gates report rather than refuse where the language they ask for is not yet settled: `intent ready` keeps its seven rows and gates on four, `capture promote` and `capture resolve` record grounds only when given, and a lapse capture with no instant records none. (iss-2609091009111294)
- The README and the roles page name the same three roles and state the intent-fidelity judgement as recorded rather than enforced, so the front door stops claiming as achieved what is still the design intention. (iss-2608290833558547)

## [0.8.0] - 2026-09-09

These notes list what was added and what was fixed; changes to earlier behaviour are not claimed until the composer can see the previous release.

### Added

- **A hook shim runs an `abcd` from PATH only when you own it.** All four shims that carry the PATH rung (UserPromptSubmit, PreToolUse, PreCompact and SessionEnd) accept a PATH-resolved binary only when `~/.abcd/path-entry` records that exact path as this machine's installed abcd, after the existing absolute, outside-the-working-tree and not-world-writable checks; a foreign binary gets the shim's loud one-line refusal naming it and the reason, and for PreToolUse that is UNGUARDED and exit 1 rather than the exit 0 a harness reads as an approval. What stops working: a PATH copy installed by an install one-liner from an earlier release carries no such record and is refused until the one-liner is re-run, which writes `path=` and `binary_sha256=` for you. The record is home-scoped and same-uid writable, so this is ownership against a hijacked PATH, not verification against a compromised account. (iss-2609012039107700)
- **A configuration root owned by another user is refused.** Where git will not answer for a tree, the rules resolver refuses a repository-shaped marker root whose owner is not the caller, fails closed on the working directory with the bundled rules and the bundled hazard registry, and names the remedy, so a repository planted in a shared ancestor cannot supply `.abcd/rules.json`, the loader kill switch or `.abcd/guard.json` to a session beneath it. What stops working: a legitimate foreign-uid checkout, a CI runner or a container bind mount is refused until its root is declared in `~/.abcd/trusted-roots`, which is read only when it is a regular file this uid owns that no one else can write, so the tree under judgement can never assert its own trust. (iss-2609020259564193)
- **`abcd spec close` states the shipping judgement.** It takes `--impact`, stamps a supplied judgement onto an intent that carries none, validates one the record already carries at the same bar the seed applies, and refuses a flag that disagrees with a recorded judgement. What stops working: closing a spec whose intent declares no impact, with no `--impact` supplied, refuses instead of shipping a record that the record gates then reject, so a plan-and-ship sequence driven entirely by abcd's own verbs either records the judgement or says it is missing. (iss-126)
- **A cold reading is commissioned with two things: where it stands and what it reads against.** `abcd reading assemble --position <position> --target <commit>` is the whole invocation, what the reading is handed comes from the committed preset entry for that position, and the manifest records the entry applied and its hash, so a run is reproducible from the commit it names. What stops working: the `--scope` operand and its override stamp are withdrawn, and a third operand of any kind is refused by name, so widening or narrowing what a position reads is a reviewed commit to the preset file rather than a flag typed at the prompt. (itd-2609021003095168)
- **The comparative reading can be commissioned.** `abcd reading assemble --position comparative --target <commit>` derives from the record the one committed widening run at that target whose items carry no disposition and no admission, and hands the reading that run's returned configurations, projected to the two fields the widening body carries, together with the six declared selection criteria and nothing else from the readings store; if no run qualifies, or more than one does, or any item already carries a fate, or the run returned fewer than two configurations, the assembly refuses and says which. The derivation reads "at the target" as reaching an ancestor when every path changed between the two lies inside the durable readings store and the issue ledger's own record families, so committing an ingest's records, the act the design sequences between an ingest and the next reading, keeps the run eligible, and the comparative manifest carries `candidate_run_target` beside `target_commit`. A reading that returns no items commits at every position as a run with an empty item set, while a run whose every item was refused stays a list-level refusal, because those are different facts. (itd-2609020625407419, iss-2609021833302981, iss-2609021153269181)
- **The record's own vocabulary is committed.** Nine core glossary entries fix one spelling per sense for phase, plan, roadmap, record, surface, ledger, construal, reading-position and loop, each with a repo-relative link to the chapter it lives in, and the roadmap phases README and the intent surface page each point at the entry for the word they use; a ledger bounded context commits nine more terms as they presently stand, so the vocabulary a widening reading is handed contains the words the construal is written in. (iss-2609012245352480, iss-2609012259586524)
- **The site export carries the glossary.** `/record/glossary/` renders one page per entry in the explorer's navigation, and the first use of each entry on a rendered record or entry page links to it, aliases included, case-insensitive and whole-word, with dedup by entry rather than by spelling so a term's aliases together earn one link. A use inside a code span, a heading, an existing link, or on the term's own page is left as the record wrote it, and a repository keeping no glossary gets no pages, no navigation entry and no links. (iss-2609020922150364)
- **`abcd decide "<title>"` mints a decision record.** It allocates `adr-<yymmddHHMMSS><rrrr>` through the same record-id seam issues, intents and specs use and writes the ADR skeleton to `decisions/adrs/`, so two branches deciding on the same day cannot allocate one ordinal for two decisions. One derivation serves every reader of an ADR id or filename, so the hand-numbered ordinals and the minted stamps resolve, lint, sort and dispatch side by side, with ordinals ahead of stamps in the index order. (iss-2609012206053814)
- **The cold-reading exclusion floor names the local ledger tier.** `.abcd/.work.local` is a declared floor entry citing brief invariant 14, so every manifest asserts that framing traces and declined construals were refused and the assertion is enforced rather than left to a reader's inference. The core assembler version reaches 1.8.0 in this release, the floor entry taking it from 1.2.0 to 1.3.0 as the first of six steps, an added floor entry being an added promise rather than a rewording, and the charter's rendered table carries the row. (iss-2608311238236490)

### Fixed

- **Every record-writing verb addresses the checkout's own store.** capture, decide, spec, memory, intent and ideate each resolve the checkout root through one promoted primitive before they build a request: run from a subdirectory they address the checkout's ledger, decision store, spec store, intent store, memory substrate or verdict record; run outside a repository, or in a repository-shaped tree git will not answer for, they exit 2 with nothing read or written; and a store already sitting below the checkout root is named on stderr and left untouched. The cost the resolution removes is a record filed where no gate, no release cut and no reader looks, written with every appearance of success: a read from `internal/core` answering with an empty ledger against 365 open records, and a write minting a second store under that directory behind a repo-relative path that reads exactly like the checkout's own. (iss-2609090951291524, iss-2609091707224329, iss-2609091729516940)
- **A wired SessionEnd hook stores a transcript on a machine where `ahoy install` never ran.** The transcript store is user-level, self-creating and keyed on the repository's root-commit SHA at `~/.abcd/transcripts/<root-sha>/`, with `records/` and `staging/` beneath it, so capture carries no install precondition and a session ends with a stored transcript rather than a stderr line and exit 0. A per-repo location is an opt-in pull declared in `~/.abcd/local-transcript-roots`, home-scoped, uid-owned and not other-writable, landing in the gitignored `.abcd/.work.local/transcripts/`; a corpus at `~/.abcd/history/<root-sha>/transcripts/` is moved into the store on first resolve, reported on stderr, and tombstoned at the old path. (iss-95)
- **Every install route that leaves an abcd on PATH records it.** All three install one-liners write `path=` and `binary_sha256=` into `~/.abcd/path-entry`, and `ahoy install` stamps the record for its pinned symlink and its `--dev` shim as well as for the owned copy, under the spelling `command -v abcd` prints and the hook shims compare, so the bootstrap refreshes such a copy on the next release and the status board owns it instead of classifying it foreign. An owned entry the record does not name raises a required, resolvable `symlink.unrecorded` gap, so an install that reports itself healthy while every hook prints its degraded-route refusal can be healed by re-running the verb; uninstall drops the record with the entry it names and only that one, so nothing that later occupies the vacated path inherits the ownership claim. (iss-2609012111159045, iss-2609091126475539)
- **`abcd update` replaces the running binary when its release has been deleted from the forge.** Ownership is proven first from the running executable's own identity (`os.Executable` with symlinks resolved, then `os.SameFile`: the bytes that loaded the code asking the question cannot be a foreign binary) and then from the `~/.abcd/path-entry` install record, neither of which a release deletion can revoke; the published-manifest walk dates the file rather than proving it, and a file it cannot date is reported as an unpublished build with its digest. The refusal that remains reinstalls over the file and names the one-liner and `ahoy install`, rather than directing the reader to delete the only tool that could reinstall. Pre-1.0.0 binaries are out of scope: the mechanism is fixed, the historical population is not rescued. (iss-2609012000222546)
- **`ahoy install` run from a terminal reaches the verified cache.** The bootstrap stamps the data directory it provisioned the plugin root from into `<plugin-root>/.data-dir`, and the resolver falls back to that stamp, validated as an absolute existing directory, when `CLAUDE_PLUGIN_DATA` is unset, so the install the guide tells a reader to run from their own shell lands the owned copy rather than the pinned symlink that dangles after the next plugin update. The artefact is still re-hashed against its recorded `binary_sha256` before any copy, and the degradation note names every source tried. (iss-2609012111168716)
- **The bootstrap says what it declined to do.** The migration seed prints a notice when it refuses a root binary whose hash does not match its recorded provenance, and the PATH-copy refresh names the copy it left untouched, in tilde form, with the reason, so a copy that has quietly stopped being refreshed is a line on stderr rather than something a reader discovers when `abcd update` or the status board calls it foreign. (iss-2609012111160075)
- **A mistyped sub-verb refuses instead of minting a record.** `abcd intent` and `abcd capture` decide on the shape they already judge: a whitespace-free token followed by a record id is a subcommand call whatever its edit distance, so it exits 2 and lists the registered sub-verbs rather than filing the typo as the title of a new draft intent or a captured issue in the durable tier. Genuine prose of two or more words still files, and the near-miss did-you-mean, the retired-spelling successor and the lone-token message are unchanged. (iss-2609091647589392)
- **A multi-line refusal renders as the lines it was written as.** The release surface routes a multi-line reason through the block sanitiser, which neutralises a control sequence while leaving the line structure intact, so the surface guard's list of what narrowed since the anchor tag, the stale-intent refusal and the findings gate's enumeration of the records blocking a cut each read one record per line at the terminal instead of one run-on paragraph with question marks where the breaks belong. A single-line reason keeps the single-line sanitiser, and an escape sequence is still neutralised. (iss-2609091046297503)
- **`abcd ideate record` refuses rather than committing an unscanned verdict.** Every free-text field of the verdict, the idea, each claim and its primary source, each grill note, each kill attempt and each rejected alternative with its reason, is redacted on the way into the validated document, ahead of the terminal neutraliser and well ahead of the renderer, with the deterministic literal-`$HOME` backstop the history and memory stores apply on the same boundary; the fully rendered record and the composed decision-log pointer line are then re-scanned together and any blocking residual refuses the write. A scanner that is unavailable or degraded fails the run closed, which is the posture of the committed tier ideate writes into, and because the record write is a one-shot exclusive create, a refusal leaves no partial document behind. The result carries a redaction count, so a composer learns it has just pasted a credential. (iss-2608291817368607, iss-2609020127281995)
- **Agent-supplied prose is redacted before it reaches a committed record.** The intent-audit ingest routes per-criterion rationales, gap-audit claims, scope-condition rationales and narrowings, evidence refs and quotes, and the dead-letter reason through the privacy redactor before the terminal neutraliser, with the scanner built once per ingest and failing closed before any block is composed. A field is excused only where a validator constrains it: `policy.rubric_hash`, `policy.prompt_hash` and a present attestation digest must read `sha256:` followed by 64 lowercase hex or the payload is quarantined, while `verifier.id`, `verifier.version` and an attestation's kind and ref take the same prose redaction the rationales do. The reading ingest does the same for every payload-derived string bound for `run.json` or `refusal.json`, including a refused item's criterion and candidate id, the unknown and reserved field names, the out-of-vocabulary value and the recorded instrument identity. (iss-2608300924205748, iss-2609022002241168)
- **A memory page filename is judged at the write boundary and refused, never rewritten.** The store redactor judges the joined page name, the three components the name parses into, and every suffix beginning immediately after an underscore, at a hard-fail-secrets bar, so a credential whose own prefix straddles a separator, `topic_ghp_` followed by its body or a Stripe live key split across domain and slug, is caught where a component split falls exactly at the missing word boundary. A refused page reaches neither the file, `index.md`, `log.md` nor the registry back-link, and an ordinary page whose domain is a short real word such as `api`, `git` or `ghp` itself still writes. (iss-2609020321100138, iss-2609090953184203)
- **A truncated or narrowly rewrapped private key is redacted.** A visible body of sixteen to thirty-nine characters opens a PEM block on two grounds that both have to hold and that width says nothing about: the header was pasted, its marker being the whole content of its line rather than named inside a sentence that runs on past it, and the run carries a byte of the base64 alphabet outside the letters, a digit, a plus, a slash or the pad. That covers the key a mail client, a terminal rewrap or a log rotation leaves as a header plus one short line, without readmitting a mentioned header opening a block on any sixteen-character word. The cost is stated in both directions: a real body of that width is still missed where its header carries prose after the marker, or where its run happens to be letters only. The armour, characteristic-width and consecutive-pair routes are unchanged, and no entropy bar is read. (iss-2609090932441377)
- **A secret inside an archive or a compressed image chunk is a finding.** The payload scan decodes zip, gzip, bzip2, zlib, tar and PNG's compressed chunks (IDAT, zTXt, a compressed iTXt, iCCP) through the standard library alone, keys the format on magic bytes rather than on the filename so a zip renamed `.png` is labelled and decoded as a zip, and scans what comes out with the same byte rules. Each walk proves the bytes were read rather than assuming it, and decoding draws on one budget per payload file, 4 MiB of inflated output, four nesting levels and 1024 entries, so a bomb is refused rather than exhausting the host. A format with no standard-library decoder, including xz, 7z, zstd and any unrecognised magic, stays named as content-unverified rather than reported clean, and the report carries the decoded tier, the unverified tier, the reason per unverified path and the magic-keyed format separately. (iss-2608291832160371)
- **An install answer of `yes` never switches the deep secret scan off.** The collect-missing `scan_deep` slot re-checks the prompter's answer against its declared choice set and returns the partial-install path on anything else, naming the unfilled slot, exactly as the `docs_target` and `oracle_backend` slots beside it do, so an unparseable answer cannot resolve to a weaker scan than the one the operator asked for. An explicit `false` still disables the deep scan deliberately, the choice set and its default are declared once, and a refused prompt takes the documented default. (iss-2609090642031172)
- **A record gate reads the value a YAML reader reads.** The one same-line frontmatter scanner strips a trailing comment, starting at a hash preceded by whitespace and outside single or double quotes, so a hash inside a quoted value or with no whitespace before it stays part of the value, and every gate and every store inherits the strip rather than each predicate anchoring on the last byte. Emptiness is decided by the class of node a value spells, null, empty flow collection or empty string, after reading off its tag, anchor and alias properties, so `!!null null` and the fully spelled null tag answer as `!!null` does, and no eleventh literal has to be enumerated. No YAML dependency was added. (iss-2608301744268001, iss-2608301808198621)
- **A committed lint config cannot walk the record gate outside the repository.** Every configured repo-relative path is checked for containment at config load, through the canonical relative-path predicate rather than a second one, refusing anything absolute, unclean, backslashed, or climbing out with `..`: the top-level roots list, each rule's sixteen path fields, every `record_stores` key the config writes, and each index-drift document and directory pair. A value that escapes never reaches a path join, so a gate cannot be pointed at frontmatter outside the checkout and made to echo it. (iss-2608301308367566)
- **An inlined drawing cannot style the published page.** The site's SVG attribute gate holds an inlined drawing to a closed allowlist built from the committed drawings plus the standard presentation and geometry set, refusing `style`, `class`, foreign namespaces and anything unweighed by name, alongside the existing scheme checks on `href`, `xlink:href` and `src`. Inline CSS on the root element cannot beat the page's own rules, and a child cannot position itself to the viewport. (iss-2609081940398387)
- **Every site manifest path field is held to a closed set.** `home.hero.page` and `home.chapters[].page` are closed to `docs/` and `site-src/`; the quote-type fields, `identity.file`, `ui_strings`, the deferred feature quote paths, the contributors policy file and the unresolved-reference baseline, each take a closed set declared for that field; and every manifest path field refuses the git directory through the shared gate. So a manifest edit cannot compose `.git/config`, a dotenv file, or a path under the gitignored local tier into the published site, which matters most for the contributors policy file, whose non-first-bullet parts render the whole matched section verbatim. `.abcd/site.json` is code-owned, and the committed manifest still loads. (iss-2609081940475662, iss-2609090951279243)
- **A human author keeps their commits on the contributors page.** The bots row demotes on a structural machine signal, a `[bot]` name suffix, or a vendor-name match together with a machine mailbox, so a conformant `Assisted-by:` trailer whose vendor token happens to equal a single-token git author name cannot move that person's whole shortlog into tools, while a vendor at a noreply address stays where it belongs. The model chart tallies only trailer-shaped values, clipped to the attribution gate's own grammar, so a free-form second trailer line is not published as a bar label. (iss-2609081940550352)
- **The homepage features an intent whose audit actually passed.** The acceptance rollup is read from the first `Audit Notes` section alone, through the package's own fence-aware section walker, a negative count is refused outright, and a document carrying a second section of that title is treated as malformed, so neither a fenced rollup line nor a duplicated section can lift a concerns-only audit onto the feature block. The real tree's met set is unchanged at 26 of 41 shipped intents. (iss-2609081941073604, iss-2609090951277880)
- **The homepage feature block credits the release that shipped the record.** The changelog walk reads every handle on a line out whole through the package's own handle pattern and compares it entire, so `itd-1990` cannot be read as a credit for `itd-199`; it disqualifies a handle glued to a hyphen on either side, so a compound such as `fix/itd-199-cleanup` credits nothing; and it tracks fences ahead of the dated-heading test, so a handle inside a fenced block is not a credit and a fenced dated heading moves no version cursor. Newest-section-first is unchanged, and the committed changelog's own credits are corrected, `itd-1` taking 0.2.0, the release that names it. (iss-2609081941074556, iss-2609090951280114, iss-2609090951287232)
- **One declaration governs the Go toolchain and the format gate.** Every `setup-go` step in the four workflows, and all three in the scaffold template, resolve the toolchain from `go.mod`, so bumping the go directive moves every lane and the format gate together with no workflow edit and no scaffold-time snapshot to go stale. The release verify job invokes the same `make fmt-check` definition CI invokes, and the scaffold template's bare branch runs the gofmt under the GOROOT the adopter's own declared toolchain resolves to, so a managed repo receives a pinned format gate as its starting position. The roster is derived from the tree rather than hand-listed: a sweep over every workflow and every scaffold template refuses a literal version pin and a gofmt that PATH resolves. (iss-2609090951291799, iss-2609091128354325)
- **One create-then-prove directory primitive, with the weakest caller hardened onto the strongest guarantee.** `fsutil.EnsureRealDir` is the create-then-prove step and `EnsureRealDirAll` is that step walked over a chain, with the create mode as a parameter, so private stores keep 0o700 and the record store keeps 0o755 and no directory on disk changes. The chain form proves every level as it creates it, closing the symlinked-ancestor hole the intent store's own variant recorded in its doc comment, and the name joins the canonical-primitive detector's list so a fourth copy cannot land quietly. (iss-2609091128479544)
- **A cold reading's manifest says exactly what was examined.** The include table and the exclusion floor describe one set, item by item: every row carries a declaration of whether the floor parses what the row admits, a markdown document the floor cannot resolve is refused at admission and named rather than travelling unscanned, and a source or test file, which the floor does not parse, is admitted only when a committed preset entry opts it in, travels whole, and is marked `unscanned` in the manifest. The key and heading exclusions are asserted per item and only for the items the floor parsed, so a scan that ran and a scan that never ran produce different artefacts, and a record-shaped document inside a Go fixture arrives disclosed rather than silently. The brief's surfaces, internals, delivery and meta chapters join the object as brief current text, the evidence chapter staying excluded with its ground stated in the table, and the shipped intents leave the widening position, which neither design document lists in its object, the floor asserting that withdrawal. (itd-194, iss-2608301450065320, iss-2609021153264023, iss-2609012259587904)
- **Five ways an excluded key or heading could travel into a reading bundle are refused by shape rather than by spelling.** A delimited block that does not open at line 0 but opens one to a reader of the bundle, because only blank lines, whitespace, a byte-order mark or an HTML comment precede it, is refused and named with its displacement, while a delimiter after real prose stays a thematic break and opens nothing. An explicit key in a flow mapping is refused whatever the key is called, beside the nested block-sequence mapping. The fence mask starts after the frontmatter block closes, so nothing inside the block can switch the excluded-key scan off, and a fence delimiter inside the block is itself refused. An attribute value that opens on the line after its equals sign is refused rather than guessed at. A CRLF blank line bounds a raw heading element as an LF one does, and an opener that reaches the end of the document with neither a hard nor a soft bound is refused as a heading element that is never closed. (iss-2608301237456350, iss-2608301251398360, iss-2608301350533102, iss-2608301350534164, iss-2608301421380392)
- **The assembler runs over this repository's own corpus.** The markup-shape refusal reads the unfenced body, with fenced lines blanked rather than dropped so a match offset still counts the document's own newlines, so an admitted document showing an HTML attribute in a code block assembles while the same shape outside a fence still refuses. The 21 glossary records open with their frontmatter delimiter at line 0, the attribution comment sitting verbatim on the line immediately after the block's closing delimiter, so `reading assemble` refuses at no assembling position over the committed tree. (iss-2609021954509554, iss-2609021457186209)
- **A committed preset entry states what a position is handed and what it costs.** Each entry names the object set the run is about, the kinds admitted within it, and the estimated-token window it was calibrated for, beside the figure measured and the commit measured on, and changing any part of it is a commit. Each position is handed its own entry, so the three assembling positions' default item sets are pinned by digest and asserted distinct, and two assemblies of one entry produce byte-identical bundles: what a position reads moves by a commit to the preset file and by nothing else. The drafts and planned rows narrow by the entry's record list exactly as the shipped row does, with the readings companion's admissibility surviving as an entailment-only `admit_drafts_and_planned` switch that defaults off and is refused at load anywhere else, so the entailment position is handed the ten Iteration 2 intents beside the fifteen workstream intents rather than all 147 on the tree. An eval dry-run-assembles every assembling position on a clean clone of HEAD and fails past the declaration, naming the position, the measured figure and the declaration, and the size report states any total over the two-hundred-thousand-token target. (itd-2609020625400445, iss-2608311501186646, iss-2608311501240566, iss-2609021748300398)
- **The entailment size report states the mechanism proportion.** Counted per file from the candidates by path and field, it says how many projected intents carried a `## Mechanism` section, how many carried the `None stated.` nullity, and how many carried neither, which is the yield bound the readings companion asks to be reported beside the findings rather than discovered afterwards. No other position's report carries the statement, and no shipped intent is backfilled. (iss-2609012259585189)
- **An intent a reading occasioned says so, from both ends.** Promoting an accepted reading item into an intent draft writes the draft's `origin` as `contributed-by-reading` naming the run and the item, and stamps the item's `promoted_to` pointing forward, so the genealogy is readable from the record rather than from the commit history, and the provenance lint that resolves that pair has a writer producing it. Promoting an issue keeps saying `extracted-from-record`, because an issue is something a person noticed and a reading item is something an instrument returned. (itd-2609020625400169)
- **The four cold-reading definitions state the ordering rule the companion states.** The blindness core's fourth condition opens "Items are returned in the order they arise in the object", byte-identical across the four definitions with the rest of the condition unchanged, and the four `prompt_version` values move together with one entry naming them. (iss-2609021153261145)
- **The comparative dirty gate covers the records the derivation reads.** Any dirty path under the ledger's dispositions or admissions family counts as included at the comparative position, both roots derived from the ledger's own path constants rather than named literally, so a committed disposition deleted in the working tree alone, or an uncommitted admission that would disqualify one of two otherwise-ambiguous runs, refuses the assembly and names the record. A manifest therefore never promises a re-run that would derive a different candidate set, and a clean tree carrying committed fate records still derives. (iss-2609021950351082)
- **A committed reading run cannot turn the regime guard red.** The operator-surface walk skips the readings record family, derived from the schema's own directory constant rather than a literal, so `run.json` and `refusal.json`, which carry the regime the design requires the position's definition to stamp, are read as records a verb writes rather than as configuration an operator could set, while a regime key planted under `.abcd/config/` is still reported. (iss-2609022252265901)
- **The reading verb's help and its plugin page describe the code.** The bare verb's `definitions` field is what the definition locator resolved, and a definition silent about its position or its regime, or stating another position's, refuses the whole verb with exit 2 rather than being listed. The ingest verb's help says that a refusal after the run's identity is proven writes its refusal record and rolls back that run's own never-committed reading records, qualifies the durability claim to nothing durable because the stage root and its lock are created first, splits the orphan sweep into its two outcomes, and points the reserved-name rule at the table the gate reads. Each sentence is held to observable behaviour by a test, and the generated CLI reference and the brief chapter carry the same corrections. (iss-2608311039586922, iss-2609020843067458)
- **A refusal names only the stages that still stand.** The ingest result's `pending_stages` subtracts the stage the run's own rollback clears, so the disclosure a refusal renders names only the stages still standing after the invocation, in exactly the case that disclosure exists to describe. (iss-2609020848468450)
- **A reading refusal reads as one prefix.** Every `reading` sub-verb composes its refusal from the verb name plus the core message with the core's own `reading: ` tag trimmed, through one helper, so the terminal shows a single tag rather than `abcd: reading: reading: ...`, in text and in `--json` alike, and the core stays the canonical owner of the tag its refusal records and tests read. (iss-2608311145286014)

## [0.7.1] - 2026-09-02

These notes list what was added and what was fixed; changes to earlier behaviour are not claimed until the composer can see the previous release.

### Added

- **Updating abcd is now one verb, and it is always the user's verb.** `abcd update` completes what `abcd version --check` reports: it names the release it resolved, or takes an explicit tag, fetches the binary for this platform over a pinned transport, verifies it against that same release's `checksums.txt` before anything is replaced, swaps the PATH-installed copy atomically, and prints a receipt naming the origin, the old and new versions, and the digest it verified. Where another owner is in charge it refuses and names that owner's path instead — a plugin-root binary takes a plugin update, a package-manager install takes the manager's own upgrade command, and the dev shim is never silently replaced. abcd still never looks for an update on its own. (itd-130)
- `abcd version --check` now follows an available update with a `next:` line naming the command your install shape actually takes, carried as `check.next_step` in `--json`, and the eight schema-too-new refusals name that command too instead of saying only "upgrade abcd". (iss-2609012111168872)
- `scripts/pr-keep-current.sh` merges the base branch into every armed auto-merge pull request that is behind and not yet queued, once or on a watch loop, so a repository whose main protection combines a merge queue with the strict up-to-date policy stops stranding armed pull requests outside the queue that already gates them. The strict policy stays, and CONTRIBUTING points at the script. (iss-2609012202237613)

### Fixed

- **A command line the guard cannot parse is no longer run unguarded.** GHSA-5wx3-2c86-fjpx (CWE-636): the wired pre-tool-use hook failed open on two tokenizer states every shell an agent runs under executes — a backslash as the last byte of the line, and a here-document body that never reaches its delimiter — and ordinary input reached them, because a here-document whose redirection line ended in a list operator, and a delimiter that is not letter-led such as `cat <<20` or `cat <<$D`, both put document text into command position where one apostrophe raised the unparsable error. A stray later delimiter could instead swallow the real commands between as document body — a silent allow. A pending body is now consumed at the newline that ends its redirection line whatever that line ends in, a trailing backslash is parsed as bash parses it, an unterminated document takes a fail-closed block, and `guard check` and `guard hook` return the same verdict for the same command whether or not it ends in a newline. (iss-2609012040003576, iss-2609020347585681, iss-2609020543544634, iss-2609020348030423, iss-2609020450405136)
- GHSA-3w99-pgv4-8g55 (CWE-184): a hazard whose argv bash rewrites by glob expansion was an allow, because nothing recorded that a metacharacter was unquoted. The tokenizer now records per token that it carried an unquoted, unescaped `*`, `?` or `[`, and the matcher compares such a token as the pattern it is at every position an entry constrains, reading a globbed short cluster fail-closed and opening the payload of a globbed interpreter name such as `s? -c` or `ev?l`. Unconstrained positions are never compared, so `ls *` and `git add *.md` are unchanged. (iss-2609012040008545)
- GHSA-m2r8-fx7r-rq34 (CWE-184): the guard allowed a git hazard whose subcommand git rewrites from configuration the matcher stepped over. It now reads the alias declarations a segment carries itself — `-c key=value`, `--config-env` in both spellings, the `GIT_CONFIG_COUNT`/`KEY_n`/`VALUE_n` triple and `GIT_CONFIG_PARAMETERS` — and appends the command git would actually run, following a nested alias up to four hops and handing a `!`-alias body to the same inspection an execute-a-string payload gets. Each bang body also gets its own chain range now, so a `cd` in one body no longer reads as preceding an `rm` in another, while a `cd` and an `rm` in the same body still chain and block. (iss-2609012040016236, iss-2609020450498573)
- **A pasted private key no longer reaches disk with its body intact.** GHSA-29jw-3jg9-qmhx, GHSA-5qr6-f78x-g2cx and GHSA-gmp7-9rvm-qcr3 (CWE-312): the issue ledger, the memory store and the transcript store each matched the PEM BEGIN header alone, masked that one line and committed the base64 body and the END line verbatim — while reporting the text redacted. The shared scanner now covers a same-line body through its END marker and consumes the body-shaped lines that follow, through the END line, into one placeholder bounded at 4096 lines, so the record filename, the page body, the kept original and the stored transcript carry no body line. It covers the common renderings and not every one; the shapes the header pattern still cannot detect are recorded as an open follow-up rather than claimed closed. (iss-2609012029335752, iss-2609012029335717, iss-2609012029344995)
- **Every git identity you have is redacted, not only the one this repository resolves.** GHSA-rvhr-3455-c5jw, GHSA-gxhr-pmwv-r99p and GHSA-v826-5jf4-p8xg (CWE-359): the issue ledger, the memory store and the transcript store keyed redaction on the single effective `user.name` and `user.email`, so a repo-local or `includeIf` work persona displaced the global identity in the matcher set and the other one was stored in clear text. The probe now lists every value git resolves for the repository — system, global with its includes, and repo-local — and the matchers alternate over all of them. (iss-2609012029342529, iss-2609012029341137, iss-2609012029342817)
- A CI, `direnv` or rebase persona is redacted too. `GIT_AUTHOR_NAME`, `GIT_AUTHOR_EMAIL`, `GIT_COMMITTER_NAME` and `GIT_COMMITTER_EMAIL` outrank every config file when a commit is written but `git config` never lists them, so they were an identity source nothing redacted. They are folded into the probe's other-identity sets under the same guards as the config values — and only as others, so an injected variable can add a redaction target but can never displace the identity the config resolves. (iss-2609020128539293)
- **A memory page's frontmatter is redacted, like its body.** GHSA-x46m-mw9h-5jwj (CWE-312): `WritePages` redacted only the page body and dumped the frontmatter verbatim, so host-supplied `recall`, `contradicts` and citation scalars, a fetched origin and title, a detected licence and the weighting note reached the committed store unscanned — and on `abcd memory ask --file-back` those fields are host-supplied. Every string leaf a write introduces now goes through the store redactor under the same fail-closed gate as the body, and the sources registry is judged against a baseline copied before the merge, so a fresh entry is redacted while a leaf the registry already held is not re-judged. (iss-2609012037432966, iss-2608291941064448)
- A secret can no longer enter the memory store as a map key. The write-time leaf walk sanitised every string value a write introduced and never looked at the keys it walked, asserting in its own comment that keys are schema-fixed — false for the page `source:` block, which admits any identifier-shaped key. An introduced key is now judged by the same redactor before the value under it, and a key carrying a blocking secret or identity span refuses the whole write, naming the label and the kinds but never the key, because here the key is the secret. Refusal rather than rewriting is the rule: renaming a key renames the field a reader looks up, and dropping it discards the value it names. (iss-2609020239008775)
- `abcd memory ingest` no longer writes a URL credential into the committed store. Basic-auth userinfo and credential-shaped query keys are stripped from the fetched final URL before it becomes the page origin and title, so they reach neither the page frontmatter, nor `.sources_index.json`, nor the `--json` result, and every fetch failure, byte-cap refusal and redirect-count refusal renders the source with the password masked and those keys dropped. (iss-2609020238535054)
- GHSA-35fj-9w6f-7h62 (CWE-319, CWE-311): `abcd memory ingest` fetched plaintext `http` as readily as `https` and followed a redirect that hopped off `https`, so a man-in-the-middle on a source could rewrite its text and plant a licence. It now admits a local path or an `https` URL only, refusing any other scheme by name — naming the scheme it wanted and the one it got, with userinfo masked — before the fetcher is reached, and refusing a redirect hop that leaves `https` ahead of the SSRF host guard. (iss-2609012037433158)
- GHSA-xj89-cc2c-wgwr (CWE-313): `abcd memory lint` imported no scanner, so a page whose frontmatter or body already held a token or a home path yielded zero findings and a clean exit — and `ask --file-back` deep-copied the contaminated citation and licence onto the new page, so a tainted store propagated itself. Lint now runs the store redactor's read side over every stored page, the sources registry and each text kept-original, and reports a blocker naming the finding kind and the line but never the span, so its own report stays clean; a degraded scanner is itself a blocker rather than an abort. Lint reports and never rewrites the store. (iss-2609012037430191)
- GHSA-4fmm-95pf-32c6 (CWE-150): on an empty store `abcd memory ask` returned the question raw, so ESC, C1, bidi-override and zero-width runes given on the command line reached stdout and the `--json` question field. The question is sanitised once and that one value feeds both return paths and the JSON field; retrieval still tokenises the raw question, so ranking is unchanged. (iss-2609012037425074)
- GHSA-xq36-hcgf-9wrj (CWE-693): transcript staging deduplicated on the session id alone and took no lock, so a second `SessionEnd` for one session carrying different bytes was a no-op and the drain then stored the stale copy and deleted the only copy of the newer transcript. Staging now lists, compares content and writes under the staging lock and keys idempotency on the bytes — identical bytes are a no-op, different bytes replace the staged copy and the hook says so — and a drain removes a staged file only while it still holds the captured bytes, so a mid-drain re-stage is left for the next pass instead of being lost. (iss-2609012035100572)
- GHSA-j7v5-q7x6-v3rp (CWE-354, CWE-391): the armed gitleaks augmentation silently dropped any finding whose reported value spanned lines or was not verbatim, so a secret gitleaks had found was stored unredacted. A multi-line value is now split into one finding per line, so the line-scoped seal masks every line; a non-verbatim secret falls back to the reported match; a report that places nothing fails closed; and after redaction the capture refuses when any augmented finding's bytes still occur in the text, so verification is symmetric with detection. (iss-2609012035110990)
- A benign recurrence of one secret fragment no longer refuses every transcript capture for good. Detection located the whole reported value while verification checked each fragment's presence anywhere in the redacted text, so a transcript that also quoted a standalone PEM end-of-key line could never be captured — and the unredacted staged copy sat waiting for a drain that could never succeed. Both now work at one scope: each non-blank line of a reported value is located at every occurrence and sealed there, and a value counts as located only when every one of its lines is found. (iss-2609020231145566)
- **A hostile checkout can no longer redirect or hang the issue ledger.** GHSA-fh9j-8xmg-m33f (CWE-59, CWE-400) and GHSA-865x-5m7q-qm79 (CWE-59): the ledger readers loaded every well-formed record through a bare read with no regular-file check and no byte cap, so a committed FIFO at a record path blocked `abcd capture list` indefinitely; and the store was provisioned with a recursive mkdir that followed every ancestor, so a committed symlink at `.abcd` or `.abcd/work` redirected the whole store out of the tree. Both readers now go through one guarded, capped primitive that skips a FIFO, device, symlinked or oversize leaf, and every segment between the repository root and the ledger is judged before any verb touches the store — the read-only ones included — with a missing segment created one level at a time rather than through a link. (iss-2609012036271396, iss-2609012037119454)
- GHSA-cxmf-gw6r-2pf5 (CWE-20, CWE-696): `abcd capture promote` minted the intent draft before validating the source record, so a record the package's own invariants reject — a frontmatter slug disagreeing with the filename, a severity outside the enum — left an orphan draft behind on every attempt. The pre-flight now runs the strict and invariant validators before anything is minted and refuses with the validators' own error. The orphan-draft error a failed stamp does return now prints a repair that runs as printed: it carries the required `--grounds`, quoted for a POSIX shell, so the retry stamps the same conjecture the failed promotion was pursuing. (iss-2609012037122078, iss-2609012037130181)
- The status board's next moves for an open issue run as printed. `abcd <iss-N>` and `/abcd iss-N` printed `abcd capture promote <iss-N>` and `abcd capture resolve <iss-N> "<note>" --impact <...>` without the `--grounds` both routes have required since v0.7.0, so a reader who copied either remedy — README's first-run section points at the board — got exit 2 and "requires --grounds" instead. Both now carry the argument, and a test refuses any promote or resolve next move that omits it. The wontfix remedy was already correct. (iss-2609020746547554)
- **abcd trusts a binary only from a place an attacker cannot write.** `ahoy install` took any `CLAUDE_PLUGIN_DATA` value as its verified cache, including one that is relative, lies inside the repository being installed, or is world-writable; and the hook shims' PATH rung accepted an `abcd` that `command -v` resolved from inside the working tree or from a world-writable directory. Both now ignore such a resolution, with one line naming what was ignored and why, and take their existing loud degraded path — the pre-tool-use hook still says UNGUARDED and exits 1, and no symlink heal is offered from an untrusted cache. (iss-2609012039116200, iss-2609012039117381)
- GHSA-qc3w-8pv5-crc3 (CWE-312): the `origin` remote URL was stored verbatim, credentials included, reaching `~/.abcd/history/<sha>/meta.json`, the history index, `abcd ahoy --json`, its dry run and `abcd ahoy doctor --json`. The userinfo is scrubbed before the value enters the repository identity, so every one of those surfaces inherits a credential-free URL, and a legacy credentialed entry is rewritten rather than left for an install that would never revisit it. (iss-2609012039102035)
- GHSA-m8pg-chhv-hxvq (CWE-200): `abcd ahoy doctor --json` printed two raw absolute home paths in the `history.path_stale` gap, while every other path-bearing gap in the package already rendered them in tilde form. Both render through the same display path now, and the whole `doctor --json` output carries no home prefix. (iss-2609012039103376)
- GHSA-mchq-gm34-3j34 (CWE-754): no install step rewrites an `.abcd/config.json` it cannot parse. `ahoy install` used to discard the parse error, treat the file as empty and republish a meta-only config, and to plant marker blocks against the default target while ignoring the `docs.target` it could not read. Both refuse now, through one note per run naming the file, the parse error and the repair; detection raises a single non-resolvable diagnostic instead of the gaps that armed those rewrites under `--yes`; and a run that refused its config reports partial rather than clean. (iss-2609012039102703, iss-2609012039108437)
- GHSA-vvqc-3mv2-5p49 (CWE-15, CWE-426): the rules loader walked every ancestor of the working directory and took the first one holding a `.abcd` directory, so a `.abcd/rules.json` or `.abcd/guard.json` planted above the working tree — a world-readable temp directory, or the user-scope `~/.abcd` — decided what a session's agent was told. The root is bounded at the git working tree now: the walk stops at the toplevel, a tree with no `.abcd` resolves to its toplevel, a nested repository or submodule resolves its own toplevel instead of inheriting the superproject's, and outside git there is no walk at all. The banlist root and both guard loaders share the resolver. (iss-2609012039211929)
- GHSA-22f8-qf5r-gjgq (CWE-451, CWE-1427): a `.abcd/rules.json` override replaced a bundled domain's rules wholesale and nothing downstream recorded where the words came from. Every domain now carries its provenance: the injected context and `abcd rules` render an overridden domain as `## NAME (repo override)`, the prompt-router diagnostic prints the labelled names, and `abcd rules --json` carries a source field. One effect on upgrade: an overridden domain re-injects once, because the marker moves its dedup signature. (iss-2609012039215212)
- A rules override that declares no rules is dropped rather than injected as a heading with nothing beneath it — suppression wearing the domain's name, which an agent reads as a domain that says nothing. The rest of the file still loads and one diagnostic per dropped domain names it, the file, and the deliberate route, `"state": "dormant"`; both front doors print those notes out of band, never into the injected context. The bundled defaults are still refused outright, because there a ruleless domain is a build error. (iss-2609012039210402)
- A multi-line rule body stays inside its own bullet. Only a continuation line beginning with `#` was indented, so every other one rendered flush-left and un-bulleted: a continuation beginning with `- ` forged a sibling rule and one beginning with `#` forged a heading. Every continuation line is indented under its bullet now, a line already indented keeps its deeper indent, and a blank line stays blank. No bundled default carries a newline, so bundled signatures do not move; a multi-line repo override re-injects once. (iss-2609012039227456)
- **`abcd reading ingest` no longer deletes a committed record on its way to refusing.** With an orphaned stage present and its record already in the ledger, a payload that failed the type check deleted a committed reading record from the durable tier and printed only the type error. The ingest now probes the stage root read-only, validates the whole payload, and only then sweeps — the sweep is the verb's first delete in the committed tier, and a refused run never reaches it — and a refused or failed run reports the orphans it left in place, in text and in JSON alike. (iss-2608311517509690)
- The provenance field is no longer a signature-free channel through the supply-regime gate. The semantic detectors read the body text only and excluded the envelope pattern field, so an item whose pattern carried the registry's own phrasing landed with exit 0 at every regime — a registrative pattern saying the fix is to rewrite the charter, an explicative one carrying a disposition. The signatures now read every text value an item carries, the pattern included: it is untrusted text the reading chose, every item at every regime must carry it, and it lands in a committed record. An ordinary pattern still raises nothing. (iss-2608311517547712)
- The bare reading status tells a leftover stage from an orphan, instead of calling every stage directory an orphan and promising a rollback a committed run will never get. It probes each stage's commit marker — the same probe the sweep makes — and reports the two apart: a run with no marker is an orphaned ingest whose records the next validating ingest rolls back, and a run that committed and merely failed to clear its stage is reported separately, with the render saying that only the stage goes. (iss-2609012043437282)
- The terminal help for `abcd reading ingest`, and the reference page generated from it, no longer state three things the code does not do. It says now that a refusal becomes durable once the run's identity is proven and that nothing is written before that point; that the orphan sweep rolls the run's reading records out of the committed ledger and reports the ids on every exit; and which reserved names each regime actually declares, naming the generative position as declaring none. (iss-2608311518199679)
- Three smaller defects in `abcd reading ingest`. A definition that does not resolve now refuses through the recording path, so the refusal record exists with an empty regime and a reason saying why, rather than the run being refused with nothing durable to find it by. The bounded refusal list's elision entry names no item in either durable record. And U+2800 BRAILLE PATTERN BLANK is folded to a space, so a pattern that renders as nothing is refused at every regime. (iss-2608311518250688)
- The shared untrusted-prose cleaner stops mangling what it should leave alone and stops passing what it should break. A documented placeholder inside a code span shipped as a shell redirect, because the cleaner inserted a space after every `<` — correct and load-bearing outside a span, wrong inside one — while a faithful quotation of the form `items[0] (itm-0001)` landed as a live markdown link that made record-lint refuse the whole tree. Code spans are left byte-for-byte now, with every HTML opener and comment close still neutralised outside one; the length cap cannot cut inside a span and expose its content; and the bracket-then-parenthesis and bracket-then-bracket adjacencies are broken by a single space, with the intent audit's ingest routed through the one cleaner instead of keeping a second. (iss-2609011217083577, iss-2608311504353427)
- **Updating the abcd plugin is a non-event.** The checksum-verified hook binary is no longer kept in the commit-stamped plugin cache directory that every update replaces and garbage collection later deletes: the verified release artefact is kept once in the harness's persistent per-plugin data directory and copied into each fresh plugin root, so an update no longer re-downloads about 11MB and the window in which hooks run without their binary shrinks from once per plugin update to once per released binary. The `abcd` on PATH is a regular file abcd owns and refreshes, not a symlink into a directory the harness will delete. Each plugin root still runs and verifies its own binary, and a steady-state session pays one file test and no network. (itd-132)
- An unknown command or flag says so when the binary is stale. Where abcd can prove it from disk — the command surface at the resolved plugin root documents the refused verb or flag, or the disk-only vintage says the binary is behind its checkout tip or differs from the pinned release — the error carries a second line, and the remedy follows where that binary sits: `make build`, a plugin update, or `abcd update`. A typo with no evidence behind it stays verbatim, and the exit code and JSON envelope are unchanged. (iss-2608230943088357)
- Intents and specs mint their ids through the same timestamp seam the captures family already used, so two checkouts minting in the same window no longer allocate one `itd-N` or `spc-N` by construction. The max+1 scans over the refs union, the mint warnings and the integer-ceiling guards are gone, and the per-checkout lock now only serialises the presence check and the write inside one checkout. (iss-2608210737260468)
- A blocking issue the ledger reader had to skip still blocks its dependents. The `blocked_by` projection was built from the records that parsed and dropped the skipped roster, so an open record refused as a FIFO, an oversize body or a symlinked leaf was invisible to it — the dependent rendered with an empty `blocked_by_open` and sorted ahead of genuinely unblocked work. The projection now counts the whole of the open folder, adding back the id each skipped file's name claims, in the list and the status board alike, and the skip is reported in the same result so the cause is visible rather than silent. (iss-2609020154404742)
- A derived changelog no longer claims what it cannot see. The composer's inputs are the records that shipped and never the previous release's surface, yet `Changed`, `Deprecated` and `Removed` are claims about exactly that — so the ingest refuses those three and `Security` by name, only `Added` and `Fixed` are writable, and every derived section carries one sentence under its heading saying what the notes list and what they do not claim. A record declaring a breaking impact is an `Added` line that states the break. (iss-2609011207114761)
- The documented implement loop names its last step. `abcd spec close <spc-N>` ships the linked intent, and nothing in the build-review-merge routine invoked it, so an intent whose code was on main sat in `planned` while the release cut composed from terminal folders alone — two intents delivering a breaking CLI change were about to be released with no changelog line, invisibly, because the cut exits 0. The step is now stated in the intent command page, in the definition of done beside the issue-resolution rule it mirrors, in the lifecycle diagram as a manual step nothing runs for you, and in the bundled INTENTS rule domain. (iss-2609011026401952)
- The brief describes the binary that shipped. The `abcd reading` verb and the four cold-reading agent definitions, documented nowhere at v0.7.0, are now covered with their positions, their regime fields and corrected counts; and twenty-one drifted surface claims the machine-checked layer cannot see are corrected against the code — the required `--grounds` on promote and resolve, the seven-check ready gate and the Grounds section in the intent template, the ahoy, disembark, launch, site and identity details, and the guard citation — with duplicated enumerations collapsed to one home so they cannot drift twice. (iss-2609011424033149, iss-2609011424033603)
- The release-gate receipt is held to the tree it claims to have searched. The pinned-input manifest every receipt echoes as its hash had gone stale and under-scoped the record the crosscheck must read; it now pins all 22 command pages, all 15 agent prompts and every surface chapter, and a test fails when one of them ships unpinned or the prompt is edited without its hash. The gate also refuses a `judgeModel` that is a floating alias, not only a blank one, so a receipt naming a bare family name or a `latest` alias no longer passes as the pinned snapshot the runbook requires. (iss-2609011423385217, iss-2609012020521049)
- The issue-resolution check diagnoses a stale branch as a stale branch. On a branch 235 commits behind the base, the pre-push preflight emitted 84 violations each telling the reader to resolve an issue that already sat in a terminal folder at the base; RS001 now tells the shapes apart from the base-side history and says which — rebase and name the commit, drop the trailer, or check an id that names no record anywhere. The script also runs every git call with path quoting off, so a record whose slug carries a non-ASCII byte is found by its real path rather than silently read as unresolved. (iss-2609012023256534, iss-2609012047552618)
- Tests that build a throwaway git repository no longer race git's own background maintenance. The isolated git environment carries `gc.auto=0`, `gc.autodetach=false`, `maintenance.auto=false` and `core.fsmonitor=false`, after the parent's own injection is scrubbed, so a detached `gc --auto` cannot remove a `.git` file or churn a directory under a test's own tree walk — the class that dropped one pull request from the merge queue twice within an hour. (iss-2609020319494139)

## [0.7.0] - 2026-09-01

### Added

- **A cold reading sees exactly what the assembler passed it.** `abcd reading assemble` builds one reading's input by positive inclusion and by projecting fields out of files rather than copying paths, so a record type added later is excluded by default rather than included by oversight, and every run emits a manifest naming what was passed, by path and field, hashed and carrying the run identifier, so a reader can judge contamination instead of accepting a disclosure on trust. (itd-183)
- **Four reading definitions, one blindness core.** Widening, entailment, comparative and detection each hold their own object, question and regime value, with the seven blindness conditions carried byte-identically across all four, and no position may hold another's licence. (itd-184)
- **A reading is commissioned about something.** `abcd reading assemble --scope` takes a record id (`itd-N` or `spc-N`), a material kind such as `spec`, `discipline` or `test`, or the name of a preset committed at `.abcd/config/reading-presets.json`, and passes that rather than the position's entire corpus. Presets map position to scope, `warm` is `cold` plus a delta by construction, no repository path is accepted at the invocation, and the manifest records the effective scope, its hash, and whether a run overrode the committed preset. (itd-199)
- **An assembly says what a reading would cost before anyone commissions it.** Every assembly reports bytes and a byte-derived token estimate per material kind and in total, whether or not it writes an artefact, with test files counted apart from other source. No budget is enforced and none is invented. The assembler version pin is mechanical rather than advisory, so changing the include table without moving the version is refused rather than left to a convention. (itd-198, iss-2608311949385350)
- **A reading that exceeds its licence is refused at ingest.** `abcd reading ingest --reading-json` takes the path to one reading's returned output and validates it before any durable record is written: the instrument name, manifest reference, target state and regime value are checked per run, and each item's identifier is minted at validation rather than supplied by the reading. The flag is named for what the JSON contains, following the house pattern its siblings use. (itd-185, iss-2608311725218136, iss-2608310912206941, iss-2608301726130926)
- **The read-block eval can falsify the blindfold rather than assert it.** Sentinel warm content is planted across every warm location class in a fixture repository and asserted absent from the assembler's output, on fields rather than on paths, so a leak fails the build loudly. (itd-186)
- **Amnesia is a repository property, proven by an eval.** One definition assembled twice over an unchanged repository state produces byte-identical input, with the manifest outside the comparison and paths walked in lexicographic order, so no reading run is spent evidencing it. (itd-187)
- **The scribe sees the ledger and nothing else.** Machine assistance in maintaining the ledger transcribes reading outputs and researcher dispositions, authors nothing, and never receives the shipped repository as an object of judgement, so no session holds both a reading and the ledger. (itd-188)
- **A reading record and a disposition are two acts and two writes.** A reading record carries a run-scoped identifier, a run identifier, a manifest reference, its position and regime value, and a position-typed body; the researcher's response is a second record keyed to that identifier, from a vocabulary of four states (`accepted`, `rejected`, `declined`, `held`) whose availability varies by position. The record can therefore always show that a finding existed before it was answered. (itd-180)
- **What a widening reading proposes is admitted or declined on the record.** Every admission into the candidate set carries recorded grounds, every declined proposal carries a disposition, and surprises are their own entries, so uniform adoption can be told apart from judgement. (itd-189)
- **An intent says what kind of claim each of its sections carries, and its scope conditions survive their own rewording.** Criteria stay mandatory, the mechanism claim is prompted and may be declined with a recorded nullity, and scope conditions are required or declared absent as `None stated.` Each condition carries a persistent identity stamped by `abcd intent plan` and rendered by `abcd intent --json`, so a later disposition attaches to the claim rather than to wording an edit replaces. (itd-177)
- **A shipped intent's scope conditions are dispositioned by the fidelity verdict.** Each condition, by its identity rather than its wording, receives `survived`, `narrowed`, `falsified` or `untested`, so a narrowing is stated rather than implied by silently changed text and later work inherits only what held. (itd-181)
- **abcd records why a thing was pursued, at the moment it is pursued.** The readiness gate and capture's triage routes take a `--grounds` argument over a small vocabulary (`pursued`, `deferred`, `declined`), so the reasoning behind what goes forward is recorded rather than evaporating at the gate. (itd-179)
- **Every record written through a command says where its items came from and how their text was produced.** `origin` names the arrival path (`researcher-authored`, `contributed-by-reading` carrying the run and item identifiers, or `extracted-from-record`) and `--production-mode` distinguishes `hand-written`, `dictated-and-formatted` and `scribe-transcribed`. Both are stamped by the command, never typed by hand. (itd-178)
- **A lapse in the recording discipline is itself a capture category.** A `lapse` entry names the point in the process at which the discipline was suspended, deferred or evaded, and is timestamped at the lapse rather than at write-up. (itd-182)
- The assembler's exclusion floor holds against the ways a heading or a frontmatter key can be spelled: setext and indented headings, ATX closing sequences, case variants, character and entity references, raw HTML with inline markup, HTML comments, quoted and escaped keys, block scalars and nested flow mappings are all redacted before a bundle is written. The redaction is verified against the manifest's own claim on every heading path, the verdict is deterministic rather than dependent on map iteration order, and the scans are linear rather than quadratic in file size. (iss-2608300229101513, iss-2608300258519825, iss-2608300320162381, iss-2608300349300138, iss-2608300402591658, iss-2608300846123075, iss-2608300914552505, iss-2608300915534350, iss-2608301237450133, iss-2608301237457008, iss-2608301237458660, iss-2608301237459461, iss-2608301251385581, iss-2608301350527962, iss-2608301350537306)
- An assembly refuses rather than passes a bundle it cannot vouch for: the dirty-tree gate reads renames and copies so a file renamed out of the include set cannot be silently absent from a bundle the manifest calls HEAD, a store whose directory is missing or retargeted refuses the scan, a prior run's own bundle or manifest is refused by content signature rather than by file extension and top-level parse, a definition whose regime disagrees with its position is refused, the path deny binds case-insensitively on every component as its documentation states, and the scope carried in the bundle names no repository path. (iss-2608300229102495, iss-2608300229107715, iss-2608300258510460, iss-2608311145258479, iss-2608312019544150, iss-2608312058244357)
- Everything a reading returns is treated as untrusted text on its way to a terminal and to a committed record: item bodies and refused field names are sanitised and length-capped, bidi overrides, C1 controls and zero-width runes are refused rather than written into a markdown record, `claim_type` is held to its closed vocabulary of `criterion`, `causal` and `context`, the durable refusal reason keeps the payload-derived detail that explains it instead of truncating trusted prose, the refusal list is bounded in count, and the supply-regime gate is not evaded by a non-breaking space or an invisible combining mark inside a registered phrase. (iss-2608311211235195, iss-2608311230204063, iss-2608311230204232, iss-2608311234532073, iss-2608311234540729, iss-2608311306533109, iss-2608311306535485, iss-2608311351290623)
- An ingest owns its run. A run id that already committed cannot be re-ingested, two ingests landing in the same second cannot mint one item identifier, the ledger walk and the orphan sweep are contained against a symlinked ancestor and take capture's ledger lock so a concurrent invocation's records are not deleted under it, the definition is read and hashed through the repository root, an item whose record would exceed the ledger read limit is refused before it is written rather than committed permanently unreadable, and the size estimate accounts for both the record escaper and the ledger redactor. `commands/reading.md` states which list-level refusals leave a refusal record and which cannot, because the run's identity is not yet proven. (iss-2608300227228575, iss-2608311230116767, iss-2608311230301576, iss-2608311230305308, iss-2608311234537042, iss-2608311306530338, iss-2608311306536114, iss-2608311306536908, iss-2608311351239562, iss-2608311234541392)
- The conjecture recorded behind a gate decision is written once and kept. A malformed `--grounds` value is refused before any id is minted, so a bad argument cannot orphan a draft; the substance floor counts letters rather than runes and accepts a language written without inter-word spaces, so padding, zero-width filler and invisible text do not satisfy it; control, DEL, C1 and bidi runes are refused; the write takes the ledger lock so a concurrent second grounds write cannot discard the first; a later resolve or wontfix leaves the conjecture a promote recorded intact; an unclosed comment or fence in an issue record cannot blind the triage routes; and the lint gate, the writer and the reader agree on every scalar spelling of the field, with the refusal messages naming what the author must actually do. (iss-2608300927577163, iss-2608300930057882, iss-2608301206032013, iss-2608301206034359, iss-2608301206036067, iss-2608301212428844, iss-2608301301044588, iss-2608301455387735, iss-2608301620346560, iss-2608301646042379, iss-2608301657354776, iss-2608301803423101, iss-2608301805069999, iss-2608301808193750, iss-2608301908284034)
- A scope condition's identity survives ordinary editing. The marker is recognised anywhere in its bullet rather than only at the close of the first physical line, so an eighty-column reflow does not orphan the disposition keyed on it; the claim parser and the stamper skip fenced code blocks and HTML comments, so an example under a Scope Conditions heading is neither counted nor stamped and no marker is written inside a comment; a planned intent can still receive markers; and a draft carrying two or more unmarked conditions gets its pre-write size check rather than silently skipping it. (iss-2608300210588874, iss-2608300235377731, iss-2608300235388164, iss-2608300259316871, iss-2608300352403199)
- `abcd capture resolve --production-mode` and `abcd capture wontfix --production-mode` refuse a restamp on a record that predates disclosure, rather than appending a lone production mode that the provenance blocker then reports as a state no command produced. (iss-2608300925423309)
- The outstanding-answers report speaks whenever an item is unanswered or contested. Two standing dispositions on one item are both reported rather than the first by id hiding the second; an unreadable admissions tree is reported as unreadable rather than as a missing disposition; and the admission join keys on run and proposal together, resolves handles the way the report keys them, and constrains the proposal to a widening item, so an admission naming nothing real is refused instead of passing green and admitting nothing. Both standing-disposition readers converge on one parser in the shared schema leaf, so a preamble-led or duplicate-keyed record retires nothing on either side, and each guard is pinned by a test that fails when the guard is removed. (iss-2608300257429193, iss-2608300326346554, iss-2608300349499636, iss-2608300935215868, iss-2608300939008274, iss-2608301327013320, iss-2608301411017768, iss-2608301519254240, iss-2608301519254418, iss-2608301519255871, iss-2608301649339636, iss-2608301656193936)
- `abcd lint`'s `record_schema` rule covers the record stores this release adds, and configuration cannot blind it: a `record_stores` entry is validated against the stores the scanner knows, so no committed line can point a prefix at another store's bucket and exempt that directory from the walk. A required property that is quoted-empty, blank, an empty flow sequence or mapping, or an explicit null is treated as absent by every leg that reads it rather than as present by one and absent by another; the reader clause on a missing-property finding is stated per store rather than claimed for stores that have no validating reader; and a join to a retired handle gives one answer rather than two. (iss-2608300227224016, iss-2608300320001985, iss-2608300935218982, iss-2608301308369559, iss-2608301327012166, iss-2608301411010342, iss-2608301649337965, iss-2608301656192369)

### Fixed

- `abcd lint`'s `record_schema` findings no longer assert reader behaviour a store's reader does not have. The duplicate-key finding claimed the file was skipped by every surface of its store: no ADR reader refuses a duplicated key, and the release cut reads a resolved issue record leniently and folds it into the generated changelog, so an author told the record was invisible everywhere could find it in both. The finding now names the reader that does refuse, says what does not skip the record, and scopes the first-value claim to this rule's own scanner. (iss-2608301656200729, iss-2608301813253101, iss-2608301901260678)
- The test suite builds and passes on a clean machine: the reading CLI fixture pins its own git identity instead of relying on an ambient one a CI runner does not have, and the assembler's tree walk tolerates a `.git` file that git's background maintenance removes between enumeration and stat. (iss-2609010759382400, iss-2609010818066790)

## [0.6.9] - 2026-08-29

### Fixed

- **`abcd ahoy install --attribution` no longer fails silently when the opt-in was not persisted.** A read or write failure on `config.json` appends a change-note to the receipt, so a hook written to disk without its recorded opt-in is visible instead of silently making every later plain install a no-op for that hook. (iss-2608291814553362)
- **The check job fetches full history, so the record lint's agent-diff arm actually runs.** The unbumped-edit check on agent prompts has a present base commit to diff against, and the unarmed fallback prints a warning naming the missing base rather than reporting green. (iss-2608291814568191)
- **Linting an agent prompt whose frontmatter carries only `name:` reports every applicable finding.** The missing trust declaration is recorded and the check falls through to the `prompt_version` and changelog checks, rather than stopping at the first. (iss-2608291814563353)
- **The installer names the environment it ignores when a fetch fails.** The failure message lists the proxy, `CURL_HOME` and CA-bundle variables the installer deliberately ignores and says how to install by hand, so a host that reaches the download through a proxy or a custom CA bundle is diagnosed rather than guessed at. (iss-2608291941067275)
- **A blank licence is refused on both source shapes.** One shared check trims the value before testing it, so a licence of only whitespace is refused on a `sources[]` entry exactly as it is on a single-source page. (iss-2608291814563403)

### Security

- **GHSA-fg9r-3f8g-89m6: a hostile checkout can no longer make the gitleaks adapter execute a binary it committed.** A configured or PATH-located gitleaks binary runs only when it is absolute, resolved outside the repository both lexically and after symlink resolution, regular, executable and named `gitleaks` — a wrapper or renamed binary is refused; a refusal is loud and never falls back to PATH. (iss-2608291807456485)
- **GHSA-9wv7-88w3-f77m: a release payload can no longer ship a secret inside a skip-listed file.** Skip-listed bundle files are read through the guarded, capped primitive and their bytes scanned with the secret, harness-leak and long-literal identity rules, so the verdict for a home path, an email address, a session URL, and a real name that is multi-word or at least 8 bytes does not depend on the file's extension; a file that cannot be read or is oversized is an `Unscanned` refusal that says why, rather than an unverified allow. (iss-2608291807454357)
- **GHSA-fpf2-pg82-72rj: `abcd site build` and `abcd site check` refuse a symlink in the output path** — at the leaf, at any ancestor inside the repository, at the repository root and at any `.git` holder — and a purge additionally requires a marker naming this repository's root commit and a directory git tracks nothing in. A repository that commits its built site directory is refused by `abcd site build` and must be pointed at an untracked output directory. (iss-2608291807455620)
- **`abcd launch ship` no longer publishes the operator's absolute home path inside a binary file.** The byte scan waives both halves of the home anchor — a raw blob carries no path syntax on either side of the literal — so the operator's home is reported wherever it sits in a blob, and bytes are judged at least as strictly as text. (iss-2608292034215745)
- **A page written back by `abcd memory ask --file-back` is redacted before it reaches the store.** Redaction now happens inside the single page-write primitive, so no page body lands in the committed memory store unscanned and a file-back write is scanned exactly as an ingest is. (iss-2608291814566067)
- **A home path is replaced only where it stands as a path.** The sweep, the `home_path_self` detector and the placeholder rewrite share one anchor: a name may continue only with an alphanumeric byte, so a longer name such as `/rootfs` is another name and left intact, while a punctuation suffix such as `/root-cause` or `/root.old` is swept to the safe side. The survivor gate that refuses a home path surviving redaction is boundary-aware and can actually fire. (iss-2608291814568971)
- **A caller's own home nested under a longer root is swept.** A home of two or more segments — a temporary or CI home such as one under `/var/folders` or `/workspaces` — is taken by the sweep and by the detector wherever it sits, closing the gap that left it reported by nothing when `HOME` is not under `/Users` or `/home`. (iss-2608292036125100)
- **An install receipt no longer names your home directory or username.** Every change-note that embeds an error — the history-registration lock note and the attribution opt-in notes — renders through the receipt's path scrub, in the printed receipt and in `--json` alike. (iss-2608291941060605)
- **Every occurrence of a secret on one line is redacted, not just the first.** The gitleaks adapter's findings advance a cursor past each match and key one finding per line, column and value, so a retry log or a request-and-response echo carrying the same secret twice no longer leaves the second copy verbatim. (iss-2608291814551110)

## [0.6.8] - 2026-08-29

### Added

- **`abcd ahoy remote apply` turns on GitHub native secret scanning, then push protection, on a managed repo.** It sits behind a config opt-out and the caller's confirmation, and re-running it is idempotent. (iss-2608270636272755)
- **Repository-object settings now have a source of truth in the tree.** `.abcd/work/rulesets/repo-settings.json` mirrors the desired state and the merge-hygiene snapshot (delete-branch-on-merge and the allowed merge methods), the sibling the branch-ruleset mirror lacked. (iss-2608270512210664)
- **`DECISIONS.md` is gated append-only.** Checks DA001-DA004 (tail position, preservation, per-parent merge multiplicity, no NUL bytes) run in `make preflight`, the pre-push hook and CI, so a line inserted above an existing entry is refused rather than reordered. (iss-2608271804494867)
- **A lifeboat's provenance can declare a Pass B exemption.** `_provenance.json` carries a `pass_b_exemption` marker with its reason, the embark coverage handoff reads it as a declared exemption, and an unmarked record is treated exactly as before. (iss-136)
- **Docs lint refuses an em dash inside a list item.** `punctuation/em-dash-in-list-item` is a blocker and the `spelling/*` rules warn; the seventeen existing violations under `docs/` are fixed and the writing-style guide's labels match the shipped machinery. (iss-2608280706531199)
- **The writing-style guide gains an Audience section.** Audience-by-placement is ratified as adr-53: one register, density set by the Diataxis type, self-contained sections, terminology links, and a warn-then-promote rule for preamble. (iss-2608280750324657)
- This repository's own `DOCUMENTATION` rules override in `.abcd/rules.json` tells an agent to run `abcd docs lint` over a drafted docs artefact before presenting it; conversational replies stay unlinted. The bundled default domain shipped in the binary is unchanged. (iss-2608280825450623)

### Fixed

- **A fresh plugin install no longer dies silently without a binary.** `bootstrap.sh` closes with exactly one terminal line on every path, an EXIT trap turning a silent death into the same loud refusal; the launch bundler denies released platform artefacts structurally rather than by omission; and the Cut A section 4 assertions run as an automated fresh-install self-check on a Go-free PATH. (iss-253)
- **Auto-release no longer tags the wrong commit after a batched merge-queue push.** The release content commit is derived from the receipts directory instead of `HEAD^2^` ancestry, so a batch tip cannot resolve to an unrelated PR's commit. (iss-355)
- **The secret scanner no longer truncates a match at a fixed 512-byte window.** A galloping (exponential-doubling) probe grows the adjacency window only while a match keeps running into its edge, so a match end is never a window-edge artefact; the spurious over-redaction and broken-recovery-chain shapes land as regression tests with a deterministic cost-class guard. (iss-229)
- **Record lint now sees every ledger record capture would refuse.** `checkIssueRecordShape` mirrors capture's enum-membership, kebab-slug and unknown-key checks from the shared `issueschema` home, and the per-store filename match uses `recordid.FilenameNumRe`, so a record with an unknown frontmatter key or a divergent filename is flagged instead of being lint-green and silently dropped by the reader. (iss-2608261447039180, iss-2608270908342889, iss-2608270908346617)
- **Filename and frontmatter slugs must agree across all four record stores.** The shared `recordid` splitter and the `record_schema` blocker enforce it, and the two drifted records are corrected. (iss-2608271804178239)
- **`prepare-this-repo` is self-contained.** Every adopt-phase asset resolves from the record or the embedded binary, `ahoy install --attribution` scaffolds the `prepare-commit-msg` template, and an onboarding self-containment test refuses a machine-local path. (iss-87)
- **The site's by-links arrangement comes to rest.** It is sized from what each region holds and settles under the coil's own packing rule, so it publishes no overlapping positions, and the overlapping-bubbles gate now measures both arrangements in the renderer's own space instead of the coil alone. (iss-2608231350127745, iss-2608231322321751)
- `FoldPath` applies NFC after case-folding, so NFC and NFD spellings of one directory match in every folded gate (payload destination, pack overlap, embark's claimed key) on a normalisation-insensitive filesystem such as APFS. (iss-2608270926030978)
- `ahoy` repo registration surfaces a history-lock contention failure as a change note instead of discarding it, and a concurrent double-install re-applies a pending lineage link without overwriting the winner's. (iss-128)
- `docs/requirements.txt` and dotfiles are excluded from the built site via `exclude_docs`, so the Python pin file no longer ships as a public page. (iss-2608271711538151)
- The writing-style guide and the rules loader's DOCUMENTATION text no longer claim staged masking lints: adr-54 rules punctuation enforcement mechanical-only, the em-dash rule is enforced as a banned token, and the casing rows carry permanent review labels with their corpus-evidence reasons. (iss-2608280801428646, iss-2608280813441672)
- **`ACKNOWLEDGEMENTS.md` is backfilled from the attribution review.** Inspirations entries for CARL, PAUL, SpecStory, the Karpathy LLM-wiki gist, gitleaks, TruffleHog and Rams; the Diataxis entry completed with author and CC-BY-SA 4.0; the mattpocock entry widened to four adaptations; Dell'Acqua et al. 2023 added to the references and CSL; the Horn entry carries a caveat that its URL was not recoverable; in the principles, the Weng essay is source-linked and the Iacob and GLM-5 citations carry arXiv ids; the skills' third-party authorship is recorded in the skills-evaluation note; and the itd-27 to-prd link no longer dangles. (iss-2608280824478819)
- `ACKNOWLEDGEMENTS.md` credits the external reporter's two reports and the README requirements section shape they proposed, and the adopt-their-branch default for contributors with working branches is recorded as a process lesson. (iss-2608271322159887)

### Security

- **A rule body can no longer forge a domain heading in the injected rules block.** The render site strips control characters, bidi overrides and zero-width runes and space-indents hash-leading lines, with the forgery corpus as regression tests. (iss-2608261550394120)
- **A broken repo `guard.json` no longer switches off the whole guard registry.** `guard.Load` falls back to the bundled defaults on a repo-layer error and the hook checks them, so bundled hazards stay armed instead of failing open. (iss-2608261551087492)
- Rule injection is bounded by a 64 KiB per-repo budget with a loud truncation notice; a truncated domain retries on a later prompt and is never silently dropped. (iss-2608261551077971)
- **The guard closes two shell-syntax bypasses.** An unquoted brace group such as `git push {--force,} origin main` folds into a fail-closed block instead of being read as a literal token (quoted braces, `${VAR}` expansion and a reserved-word group command keep their prior verdicts), and the zsh `noglob` and `nocorrect` precommand modifiers are treated as command wrappers so a Tier-1 blocker behind them is refused rather than degraded to a warning. (iss-2608221457227161, iss-2608270655497992)
- **The harness-leak class is defined once and enforced on three surfaces.** A live agent-session URL or a tool attribution footer is caught by the store-before-commit redactors, by `abcd lint`'s privacy rule and by the `harness_leak` record and docs-lint rule, from a single canonical pattern set carried as `scanner.OutboundPolicy`. The posting-time primitive `ScrubOutbound` exists and is tested but is wired to no command, so protection at posting time remains the re-read-and-strip policy. (iss-178)
- **Commits from a linked worktree run the private name guard.** The committed pre-commit hook resolves the primary checkout's private banlist store from inside a worktree and enforces it there, and the CLI renders the same inherited layer. (iss-370)
- The scanner's identity matchers and `$HOME` backstop now run over the percent-decoded copy of a line too, so a percent-encoded home path or email is redacted before it can enter a committed record. (iss-2608270720336165)
- `ahoy` path redaction and `fsutil.RedactRoot` fold case on a case-folding filesystem, so a case-variant spelling of HOME or the repo root is redacted instead of leaking into rendered output. (iss-2608270908341622)
- The memory store's write path sanitises frontmatter scalars and derived fields, so a committed memory page no longer replays raw control characters through `cat`, `git diff` or a pager, while the newline, tab and CR escaping provenance depends on is preserved. (iss-2608270655495573)
- **Relative-path containment is canonical and closes a Windows traversal.** `fsutil.ValidRelPath` rejects a backslash segment, so `..\..\x` can no longer walk out of the intended root on a Windows target, and the launch install-surface tree resolver delegates to it instead of a bespoke guard that missed an embedded `a/../../b`. (iss-2608280807166510, iss-2608270655490198)
- `abcd identity` refuses a positioning surface under `.git/`, so a credential-bearing remote URL in `.git/config` cannot be quoted into identity output. (iss-150)
- The `intent plan`, `intent link` and `intent create` renders route the record path through `termsafe.Sanitize`, so a hostile filename tail cannot reach the terminal as escape sequences. (iss-259)

## [0.6.7] - 2026-08-27

### Fixed

- The memory licence gate (ML001) now holds where it previously waved a page through: a licence declared as a plural classes list, a page carrying both a scalar class and a classes list, a missing source hash, an empty or junk sources list, a trailing-space or HTML-comment-led frontmatter delimiter, and a legacy body demoted by a leading comment are all caught. (iss-2608270500191643, iss-2608270500197290, iss-2608270500202696, iss-2608270926037660, iss-2608270500199536, iss-2608270500194738)
- Null and quoted-null impact values are now judged the same way across capture, record-lint and the release derivation, so a quoted, uppercase, or NULL/Null-spelt impact no longer passes one gate while another rejects it. (iss-285, iss-286, iss-287, iss-2608261132593151)
- record-lint now refuses records the capture parser and the record loaders reject but it used to pass: a duplicated or space-before-colon key, a .MD extension, a trailing-space or preamble-led frontmatter delimiter, an unvalidated intent or spec id, and a record missing its schema version. This closes the gap where a lint-green record broke every capture verb or fail-closed the whole store. (iss-2608270500206633, iss-2608270500207078, iss-2608270500208672, iss-2608270500198764, iss-2608270500207987, iss-2608270926031827, iss-2608261437041050)
- docs-lint and record-lint no longer pass with zero findings when a configured roots entry points at a directory that does not exist, which had silently disarmed every per-file rule for that tree. (iss-2608270500208736)
- A record-lint or docs-lint rule whose severity is missing or off-enum now fails the gate, instead of printing findings while the gate exits zero. (iss-2608261533033894)
- A zero-width no-break space mid-record no longer closes frontmatter early, which had let abcd intent plan write kind and spec_id into the record body and report a success that a reload showed empty. (iss-2608270926036966)
- The graveyard interpretation now canonicalises ADR ids by text, so adr-012 and adr-12 dedupe and an overlong id no longer drops its finding, and it notes every signal it truncates at the per-signal cap instead of dropping findings silently. (iss-2608270926036528, iss-2608270500195431, iss-2608270500190007)
- The issue-resolution and reviews gates no longer mis-report: they run from the repository root rather than the current directory, guard against a shallow checkout that read every commit as unreachable (which also made the reviews gate pass vacuously), refuse a bare deletion of an open record as a resolution, treat a git failure or a pathspec-scoped run as a real result, and run their self-test under a hermetic git environment that cannot corrupt the caller's repository. (iss-2608261040378346, iss-2608261132596224, iss-2608261133091276, iss-2608261437044382, iss-2608261041020040)
- A release cut now distinguishes a back-filled resolution from a fresh one, so a ledger hygiene sweep no longer re-announces old work as the current release's content. (iss-2608241612087533)
- **SessionStart notices reach the user again.** The hook now writes its text to stderr and exits zero rather than relying on a non-zero exit the harness rendered as an opaque banner with the text dropped; fixed in both the binary and the bundled bootstrap.sh and hooks.json. (iss-2608241115201044, iss-2608251011427187)
- abcd intent's spec-link scan now propagates an intent-tree read error instead of swallowing it, matching the spec half. (iss-2608261437049307)
- abcd intent reconcile and ready now canonicalise the spec id the way lint does, so a lint-green slug or zero-padded spelling no longer bricks them. (iss-2608261437047643)
- abcd capture --blocked-by now verifies the referenced record the way its own blocker check does, so it cannot write a cross-reference it would then refuse. (iss-2608261437046287)
- Lifeboat lesson prose is now cleaned through the consolidated prose path, so the pre-migration body is no longer retained. (iss-2608261437040578)
- The served install-script template now carries the eol=lf pin its committed siblings have, so it is not delivered with CRLF line endings. (iss-2608261437040448)
- Unpacking a lifeboat on a case-insensitive filesystem no longer lets two files differing only in case both plan a create, silently overwriting the first. (iss-2608270500193735)
- The documentation now states that git is a required runtime dependency, under a Requirements heading it previously lacked. (iss-2608270500210055)
- The version-recovery guidance no longer tells a user to install Go, which neither supported install route needs; it points at the prebuilt-binary routes instead. (iss-2608271014245874)
- The CHANGELOG no longer advertises a Breaking-changes section the derived release ingest cannot emit. (iss-2608261437046261)
- Corrected stale user-facing documentation: the install guide no longer attributes an ahoy-install warning to the plain one-liners, the README plugin-command count and the superseded issue-resolution rule are current, CONTRIBUTING and the CI header no longer understate the Linux leg and the record-lint job, the site README drops a theme control nothing ships, the site command description names the write posture of every form, the terminology reference no longer claims the sources corpus ships, and the preflight gate list is now derived from the recipe so it cannot drift. (iss-2608261133090830, iss-2608261437042550, iss-2608261437041111, iss-2608261437047992, iss-2608261437047965, iss-2608261533419396, iss-2608261533174500, iss-2608242043243131)
- Corrected stale references in the design record: a phantom task-classes enum and a retired review token in itd-5, work specified against a retired terminology tree in itd-43, a retired glossary term in itd-24, and an unswept intent-auditor rename across the disciplines bucket. (iss-2608261437043962, iss-2608261437044340, iss-2608261437046944, iss-2608261437043634)

### Security

- **abcd guard sees through more ways of hiding a blocked command.** A blocked command concealed in backtick substitution, launched through coproc, run under a restricted or alternative shell (rbash, yash), wrapped in a single-string launcher (watch, GNU parallel), or spelt with case-variant capitals on a case-insensitive filesystem is now flagged instead of passing unchecked. (iss-2608270500192596, iss-2608270500198285, iss-2608270500198416, iss-2608270500200205, iss-2608270500205262)
- **Transcript redaction catches secrets it previously wrote raw.** A live token embedded after a percent-encoded URL delimiter, and an ASIA-prefixed temporary AWS access key, are now redacted before a session transcript is written rather than committed in the clear. (iss-2608270500202144, iss-2608270500209138)
- abcd capture now redacts the home path before it forms the slug, so a username no longer lands in the issue filename even though the body was already redacted. (iss-2608270500209352)
- **Terminal output sanitises attacker-controlled text before printing it.** Memory-ask citations, the memory-ingest licence value, and docs-lint config severity and rule ids are now escaped, so a control or escape sequence held in a stored page or a committed config file can no longer reach the terminal raw. (iss-2608270500184205, iss-2608270500186632, iss-2608261533033587)
- Every memory-store read, and the memory lint and coverage passes, now resolve within the store root, so a committed page symlink can no longer redirect a read out of the store or hang the CLI on a device file. (iss-2608261532379188, iss-2608270735427309)
- abcd memory ingest now scans and redacts acquired source text before it is written to the store. (iss-2608270735436138)
- **Working with an untrusted lifeboat stays bounded.** A lifeboat built purely of directories, a single very wide directory, and an unbounded git read on the probe path can no longer exhaust memory before the file cap fires. (iss-2608270500202786, iss-2608270500203019, iss-2608261437048689)
- The disembark scan no longer reads files git ignores or leaves untracked, no longer falls open to a wide read on an all-ignored repository, and no longer mis-sorts the first entry of a NUL-delimited ignore list, so a packed lifeboat cannot cite or carry work kept out of git. (iss-2608241828356533, iss-2608261206490430, iss-2608261533297309)
- Persisted disembark review notes now neutralise CommonMark HTML-block openers in untrusted provenance fields, so a hostile lifeboat cannot inject markdown structure into the durable review file. (iss-2608270500196428)
- abcd launch now scans the payload on the render path that actually materialises the files, and fails closed on any include-selected file it did not scan, so a secret in an included file cannot ship unscanned. (iss-2608270735422516, iss-2608270735433799)
- launch's structural deny of the reserved namespace now applies per path segment and case-insensitively, so a nested or case-varied denied path cannot enter the release payload. (iss-2608270735428304)
- Reads a committed symlink could redirect out of the tree are now contained: site build resolves repository sources through an os.Root, and the secret scanner's config read is guarded against a symlinked .abcd ancestor. (iss-2608270735422697, iss-2608261133204171)
- urlguard now blocks the host-platform magic IP, so a fetch cannot be steered into an SSRF against the provider platform's metadata endpoint. (iss-2608270735423546)
- abcd intent now redacts caller-supplied text before persisting a draft, so a secret or home path is not committed. (iss-2608270735422415)
- The git check-ignore probes now run under the same isolated-exec pins (core.hooksPath, core.fsmonitor) as abcd's other git calls. (iss-2608270735420161)
- The published install one-liners now match the bootstrap curl lockdown: quiet-first, proxy and CA scrub, and protocol pins. (iss-2608270735421311)
- abcd ahoy install now contains its writes within the repository root, refuses a non-real .abcd directory, and no longer writes a self-referential or dangling PATH entry from a relative plugin-root setting. (iss-2608270735428527, iss-2608270500201901)
- Payload write paths are now contained: a manifest path from version-location.json is rejected when it escapes the destination, and the destination-inside-repository gate compares paths case-insensitively so a case-variant payload directory cannot slip it and write inside the working tree. (iss-2608270500214438, iss-2608270500192615)
- abcd banlist add --private now refuses to write the secret-pattern store when git cannot confirm the file is ignored, instead of writing it unignored and reporting success. (iss-2608261132593030)
- **The privacy-hygiene scan no longer reports a repository clean when it scanned nothing.** A git-unanswerable tree, an unreadable tracked file, and the audit rule's dead degradation fallback now surface as a finding rather than passing silently. (iss-203, iss-2608261132597732, iss-2608261533290815)

## [0.6.6] - 2026-08-25

### Fixed

- **The production site deploy runs as part of the release, instead of needing a manual `gh workflow run site.yml` after every tag.** A called workflow's `secrets` context is only what its caller passes: a job inside one that declares `environment:` gets the environment applied — GitHub creates a deployment record for it, which is why this read as an environment problem — and still resolves none of that environment's secrets unless `inherit` unlocked the context first. `release.yml` has carried `secrets: inherit` on its call to `site.yml` since v0.6.3, while `auto-release.yml`'s call to `release.yml` carried no `secrets:` line at all, so the chain ran empty from the top and the deploy failed on a credential that had never been conveyed — on v0.6.2, v0.6.3 and v0.6.5, each time after the binaries, checksums and attestation had already published, leaving the site on an older version. v0.6.4 never reached the credential at all: its render failed first and the deploy was skipped, which is the defect the `## [0.6.5]` entry records. The line sits on both live calls and on the same two calls in the scaffold templates, so a repository scaffolded from them starts with every level of the chain passing secrets, and `TestReleaseChainPassesSecretsAtEveryLevel` in `internal/core/site` pins all four call sites. This retracts the `## [0.6.4]` entry below, where a reader meets the disproven mechanism: a job that calls a reusable workflow genuinely cannot declare `environment:`, but the conclusion drawn from that — that the inherited set is therefore empty inside the callee — is false. Measured on a canary environment secret through the same two-level shape: a top-level job declaring the environment saw it set, nested twice with no `secrets:` line empty, and nested twice with `inherit` at the outer call set. (iss-2608250536214009)
- **Both slash-command argument hints — the one string a user reads in the picker before invoking — name only what the surface dispatches.** `/abcd:ahoy` lists `install`, `uninstall`, `doctor` and `dry-run`, each with its own flow section on the page; the bare invocation is the status render, and `identity-check`, scoped as a bare-CLI entrypoint so a hook or CI job can read its exit code, stays out of the picker. `/abcd:launch` shows `--dry-run` as the flag it is, beside the registered `ship` and `scaffold`. (iss-2608250743421381)

## [0.6.5] - 2026-08-24

### Changed

- **The install one-liner, the marketplace-add command, the badges and the citation metadata name the current organisation.** `go.mod`'s module path and the import lines in 226 Go files move with them, along with `README.md`, `docs/how-to/install.md` and two docs READMEs, `CITATION.cff`, `SECURITY.md`, the Makefile ldflags that stamp the version symbol, `mkdocs.yml`, and `site-src/install.sh.tmpl` — the script the site serves, whose URLs are what a curl install fetches. `TestInstallGuideDocumentsTheInstallAndUpdatePath` derives the documented marketplace slug from the module path, so `go.mod`, the README and the install guide move in one change or the gate fails. Changing the module path breaks any Go importer, judged near-zero cost because abcd is a CLI rather than a library and is pre-1.0. The CHANGELOG entry for the earlier transfer and the historical records under `.abcd/` keep the old name, because they state facts about the past. (iss-2608241959573830)

### Fixed

- **A record whose markdown the site renderer refuses fails before it reaches the default branch.** `abcd site build` renders the issue ledger as well as `docs/` against a fixed markdown subset and never passes text through unrendered, so one four-space indented code block in a committed issue record fails the render — and nothing caught it, because the four lint gates read records without rendering them, the screenshot workflow is path-filtered, and the CI changes classifier stands its optional jobs down for a pull request confined to `.abcd/`. The block is fenced; `make site-render` builds the whole site into a throwaway directory and keeps nothing, `preflight` depends on it so the pre-push hook catches it, and a site-render gate runs on ci.yml's Linux lane, which the classifier never stands down, so a records-only pull request is covered. It matters at this level because the production site renders the tagged commit's tree with that release's own binary: a content defect in a released tree waits for the next release rather than for a later commit. (iss-2608241845109280)

## [0.6.4] - 2026-08-24

### Added

- **The private banlist layer catches machine identifiers, not only names.** Hostnames, IPv4 and IPv6 addresses, CIDR prefixes and MAC addresses sit in the keyed private store and are refused by entry key, with the value itself never echoed, and a keyed corpus test pins the coverage. The work ships in v0.4.2; the ledger record is reconciled here. (iss-158)
- **`abcd disembark` grounds open questions, naming, glossary and internals from a repository's own conventions.** A conventions-tier adapter walks the repository's files for in-code work markers — TODO and FIXME with a trailing delimiter, plus XXX, HACK and BUG — to fill `evidence/open-questions`, and three more read `GLOSSARY.md` or `docs/glossary` for naming and glossary and `docs/architecture` and the package layout for internals — so a repository with conventional docs and no abcd record still grounds these sections instead of reporting blank. The work ships in v0.4.0; the ledger records are reconciled here. (iss-99, iss-100)
- **A lifeboat's graveyard reads what a repository abandoned, not only what it reverted.** The graveyard adapter grounds on files deleted after substantial history and on branches abandoned unmerged, so a project that walks away from work without a revert still has that work read back; `evidence/what-didnt` grounds on reverted commits alone, which is the section's declared source. The work ships in v0.2.0; the ledger record is reconciled here. (iss-98)

### Fixed

- **A fresh plugin install resolves the latest release again after the organisation rename.** `hooks/bootstrap.sh` reads — rather than follows — the redirect from the releases/latest location and parses a tag out of it with `sed`; pinned at the old organisation, that location answers with an organisation hop instead of a tag URL, so `resolved_tag` came out empty. With no cache the download path refused with a message blaming the network, and with a cache the script provisioned from an unauthenticated offline copy while asserting the wrong cause. The bootstrap, the hook manifest, the plugin manifest and the issue-template config name the current organisation, and the bootstrap test's pinned origin constants move with them. `bootstrap.sh` ships from the repository tree rather than a release asset, so the correction reaches installs on merge rather than on publish. (iss-2608241659573856)
- **The release chain's site deploy does not receive its Cloudflare credentials, and the v0.6.3 entry saying it does is false.** `secrets: inherit` is necessary and not sufficient: it conveys the caller's secrets, a job that calls a reusable workflow cannot declare an environment, and this repository holds no repository- or organisation-scoped secrets, so the inherited set is empty inside the callee and `secrets.CLOUDFLARE_API_TOKEN` resolves to nothing. The credentials were correct and correctly scoped throughout. Dispatching `site.yml` directly deploys the newest published release and is the release-day recovery documented in `/abcd:launch`. The record returns to the open ledger carrying the evidence and the three remaining options, because the choice wants a decision rather than a third patch. (iss-2608231912566984)
- **`abcd ahoy install --dev` refuses loudly when an unowned wrapper holds the target path.** `stepSymlink` names the foreign entry as a gap instead of keeping it silently, so the install says what stopped it rather than writing nothing, reporting no gap and leaving `install_mode` empty. The silent no-op ships in v0.4.1 and the loud refusal ships in v0.5.0; the ledger record is reconciled here. (iss-222)
- **The abcd binary survives a plugin update, and the PATH entry pointing at it keeps working.** The binary and its metadata live in the harness's persistent data directory rather than in the commit-stamped plugin cache directory the host re-clones on every update, so an ~11 MB download stops repeating and the cache garbage collection stops dangling the pinned PATH entry roughly a fortnight after each update; the default PATH entry is an owned copy, with a cache-directory symlink kept only as a loud degraded fallback. An owned copy has no plugin root among its ancestors, so `writePathEntry` records a home-scoped `plugin_root=` in `~/.abcd/path-entry` and `resolvePluginRoot` reads it — which is what lets `ahoy install`, `abcd update`, uninstall and the version and staleness verbs work when abcd is invoked by name from a plain terminal, where the harness variable naming that directory is absent. The work ships in v0.6.2; the ledger records are reconciled here. (iss-2608210934566221, iss-2608210934566222, iss-2608210934566230)
- **The references page fits a 360 px screen.** Long unbroken link tokens wrap inside their column instead of escaping it — `overflow-wrap: anywhere` on the references and inspirations list content, with a panel-level anchor overflow net — after a screenshot audit measured a 484 px scroll width on a tree the static mobile gate called clean. The work ships in v0.6.2; the ledger record is reconciled here. (iss-2608221342503802)
- **`abcd site build` cannot leave a file from an earlier build in its output.** The build purges an output directory that carries its own marker before writing, and refuses a non-empty directory it did not write rather than deleting one it does not own. The work ships in v0.6.2; the ledger record is reconciled here. (iss-2608221342506046)

### Security

- **The scanner's per-repo `pii.json` override is read through the shared guarded open.** `scanner.New` routes the read through `fsutil.ReadGuarded` — `O_NOFOLLOW`, a size cap and a regular-file check, with a symlinked `.abcd` ancestor refused before the leaf is opened — so a FIFO planted at that path cannot hang the read indefinitely and a committable symlink to a device file cannot grow it toward memory exhaustion. The path is reachable automatically through the session-end history capture, which holds an unbounded repository lock across such a hang and wedges transcript capture for the repository. The scanner still fails closed, and it names which of the four refusals it hit. (iss-202)
- **The bootstrap authenticates a cached binary against the release's published checksums, and refuses a non-regular file at the cache path.** Re-verifying a cached artefact against the hash recorded beside it is a corruption check and not a tamper check, because artefact and metadata are equally writable by the same user; online cache promotion fetches that release's `checksums.txt` and verifies the cached digest against the published one, while the offline path stays a corruption check with a notice naming the trust level honestly, and a poisoned-pair test pins the self-consistent case the earlier corrupt-cache test never exercised. The migration seed takes the same `[ -e ] && [ ! -f ] -> refuse` form as the main install site, checked before the lock and again under it, closing a path where one `mkdir` turned the seed's `mv -f` into a move into a directory and left every session running shell commands unguarded until a human cleared it by hand. The work ships in v0.6.2; the ledger records are reconciled here. (iss-2608210934566228, iss-2608210934566229)
- **`abcd capture` runs the redaction scanner over free text before it reaches the committed ledger.** Both ledger write paths — the capture render and the resolve or wontfix transition — redact through the scanner first and report the count of altered spans, so the person who filed the record can judge whether the redacted text still says what they meant. It redacts and reports and never refuses: the transcript store is fail-closed on the same detector, and the asymmetry is deliberate, because refusing a capture loses the finding and a ledger that rejects writes stops being written to. A per-repo `pii.json` that cannot be parsed redacts with the bundled defaults and returns a reason rather than blocking every capture in the repository. The work ships in v0.6.2; the ledger record is reconciled here. (iss-2608231025198888)
- **The hook-supplied transcript path is opened through the shared guarded read.** `readTranscript` routes through `fsutil.ReadGuarded` — `O_NOFOLLOW` plus a regular-file check on the open descriptor plus a size cap — so a symlinked transcript is refused rather than followed. This is defence in depth rather than a reachable exploit, and it closes the last bespoke external-input read in the CLI. The work ships in v0.6.2; the ledger record is reconciled here. (iss-369)

## [0.6.3] - 2026-08-23

### Fixed

- **The plugin's two halves are described separately, because they move at
  different speeds.** The surface tracks this repository and the binary tracks
  the latest published release, and prose in the README, in
  `/abcd:update`'s page, and in a refusal string `abcd update` prints had all
  said they arrive together from one release. That is the behaviour a planned
  intent wants and not the behaviour that ships, so three surfaces stated a
  future in the present tense (iss-2608231346137587 records the wider class).
  The install commands the README repeats are now pinned by the same detector
  that already pinned the install guide, so a renamed marketplace fails a test
  rather than misdirecting a reader.

- **The release chain's site deploy receives its credentials.** `release.yml`
  invokes `site.yml` as a reusable workflow, and a called workflow receives no
  secrets unless the caller passes them: declaring `environment:` on the
  callee's job gates the job but leaves `secrets.*` empty inside it. So the
  first production deploy reached wrangler with no `CLOUDFLARE_API_TOKEN` and
  failed at the last step of a release whose binaries were already published.
  The secrets were correct and correctly scoped throughout. `secrets: inherit`
  is added to the call and to the scaffold template it is regenerated from, so
  a managed repo does not inherit the defect (iss-2608231912566984).

### Changed

- **The README speaks to the person holding the intent.** It opens with what
  abcd is for and who for, then why the project's own public record is the
  demonstration rather than a claim, and it names the plugin's one-harness
  limit plainly instead of implying wider support. Installing as a plugin is
  now two copy-pasteable commands with a check afterwards, and the difference
  between updating a plugin and reloading one is stated: reloading re-reads
  what is on disk, so it refreshes the commands while leaving the binary as it
  was.
- **`/abcd:launch` explains release day to whoever is doing it.** The page
  described the verbs and not the day, so nothing told a reader that the
  release stops and waits for a human approval, where to click for it, or that
  a merge landing between the release merge and the tag invalidates the
  receipts. It now carries the seven steps, the approval gate in detail, what
  to check afterwards, and the three failure modes that look like something
  else. It also documents proving the release gate locally before merging,
  which is what turns a receipt refusal into a branch-local failure rather
  than a consumed version.

## [0.6.2] - 2026-08-23

### Added

- **The record explorer gains two pages: `/record/development/` and
  `/record/health/`.** Development reads the stores that MOVE — decisions,
  intents, specs, issues — as Foundation reads the ones that hold: a lifecycle
  bar over a folded list per bucket, each bucket stating its own true total.
  Health collects every check the record can be run against itself: unresolved
  typed references, records nothing reaches, candidate duplicate contributor
  identities with the `.mailmap` line that would fold them, authored commits
  declaring nothing, commits declaring more than one model, and the
  supersessions. A family with nothing to report says so, so a reader can tell
  a check that passed from one that never ran.
- **A print stylesheet.** The record's pages print without their interactive
  chrome, card decks fragment across sheets instead of jumping whole to the
  next one, and the relationship chart keeps its proportions on paper.

- **abcdev.app is rendered from this repository alone.** The `abcd site`
  verb family builds the whole site — the landing page composed from the
  docs under the single-source rule, the record explorer with every
  decision, intent, spec, issue and principle as a page, the relationship
  chart and genealogy, contributors and references, and `/install.sh` from
  the shared template — and `abcd site check` gates the rendered tree on
  seven fail-loud checks; production deploys per release from the tag via
  the release chain, previews ride every push to main stamped as
  unreleased, and README becomes a contributor page with its product
  narrative living in `docs/` (itd-135/spc-37, itd-136/spc-38,
  itd-137/spc-39, itd-138/spc-40; adr-47, adr-48).
- **A bare `abcd` on an interactive terminal opens with its banner.** The
  a-b-c-d signal-flag hoist renders in half-block pixels on its painted
  panel — true ICS geometry, from the livery grids — with the version beside
  it, the canonical tagline beneath, and two runnable next steps, all above
  the unchanged status board. The words are baked in at build time from the
  canonical identity block behind a drift gate (an installed abcd in a
  foreign repo never wears that repo's tagline), and the colour ladder
  resolves truecolor → 256 → 16 → mono automatically, honouring `NO_COLOR`
  and a root-local `--no-color`; mono renders the art as shade-block glyphs,
  and machine-consumed streams — pipes, hooks, `--json`, every subcommand —
  receive no decoration byte at all, the boundary now recorded as its own
  decision (adr-49) and brief invariant. Unstamped builds say
  `abcd (dev build)` honestly. (itd-112/spc-41)

- **abcd has a face: the livery assets ship as one drift-gated source.** A new
  internal `livery` package holds the canonical pixel grids for the visual
  identity — the duckling mascot, the a-b-c-d signal-flag logo (true ICS
  geometry at full size and in a two-by-two icon arrangement; the compact
  variant declares itself approximate), and
  the lifeboat mark — and generates the committed SVG assets under
  `docs/assets/img/livery/`: panel variants legible on any background,
  transparent variants labelled dark-surface-only, each on a natural and a
  square avatar/icon canvas. A package test regenerates
  every asset and fails on a single byte of drift, so the grids and the
  artwork cannot diverge. No surface is rewired yet — the forge/web logo stays
  as it is, and terminal rendering arrives with the planned banner work.
  (itd-133/spc-36)
- **The OPINIONS rules domain carries the memory-graduation principle.** A
  lesson whose "why" is a correction any agent should receive belongs in the
  repo's committed record — the `AGENTS.md` conventions section, a custom
  `.abcd/rules.json` domain, or a ledger capture — never only in one user's
  local agent memory; a memory item recalled twice is a graduation candidate.
  The bundled domain line is self-contained so managed repos receive the whole
  rule; the full principle lives in the development record.
  (iss-2608210923436594)
- **The writing style guide is a reference page.** `docs/reference/writing-style.md`
  is the canonical home for prose rules — the British/US language split,
  present-tense doctrine, Diátaxis page types, and the punctuation rules (no
  em dash in list items; a capital after a colon; lower case after a
  semicolon) — with every rule labelled machine-enforced (naming its shipped
  docs-lint rule) or review. CONTRIBUTING.md and the DOCUMENTATION rules
  domain point at it; the punctuation rules stay review-labelled until their
  lint ships.

- **`abcd banlist --json` carries the private layer's `reach` caveat.** The
  private report now includes a `reach` field holding the one-sentence statement
  of what the layer does and does not protect, unconditionally — mirroring the
  ahoy status board's `banlist.reach`. A surface that summarises the JSON can now
  relay the caveat verbatim instead of paraphrasing a reach that CI cannot
  enforce. (iss-362)

### Security

- **The issue ledger redacts on write.** `abcd capture`, `abcd capture
  resolve` and `abcd capture wontfix` now pass the rendered record through
  the same detector the launch bundler and the transcript store use, so an
  absolute home path or identity span in free text is rewritten before it
  reaches a committed file. Redaction runs before validation, so the
  validator sees the bytes that get written. It redacts and reports rather
  than refusing — a ledger that rejects writes stops being written to — and
  `abcd capture` names the number of spans it rewrote in its render, and all three report it as `redacted` in `--json`, because redaction alters
  what the caller filed. A degraded scanner redacts with the bundled
  defaults and warns rather than blocking every capture in the repo.
  Redaction runs on the free-text inputs before the slug is normalised, so
  a path in the issue text cannot reach a validator-constrained field and
  turn a leak into a refused capture. (iss-2608231025198888)

- **The shell guard recognises the `&>` / `&>>` redirection operators.** The
  guard tokenizer read a leading `&` as a background/`&&` operator, so gluing or
  spacing bash's both-streams redirection into a command (`git push &>/dev/null
  --force origin main`) split the simple command in two and dropped its
  dangerous flag out of command position — a silent allow on every blocker-tier
  entry. The tokenizer now recognises `&>`/`&>>` as a redirection (whose target
  is dropped, whose fd digit is preserved as a real argument) before the
  list-operator split. (iss-2608220131352917)
- **Record-lint reads frontmatter behind a BOM or a multi-line comment.** The
  frontmatter scanner anchored on line 0 and `TrimSpace` does not strip a UTF-8
  byte-order mark, so a record led by a BOM or a multi-line `<!-- … -->` comment
  yielded an empty field map and slipped the `no_git_metadata` blocker and the
  `record_schema` id/supersession gates entirely. The shared scanner now strips
  a leading BOM and the lint/glossary scanners skip a multi-line comment before
  the `---`. (iss-2608220134344680)
- **The shell guard recognises ANSI-C and locale quoting.** The tokenizer
  implemented single, double and backslash quoting but not bash's `$'...'` /
  `$"..."` forms, so the leading `$` prefixed the token (`$'--force'` →
  `$--force`) and a blocker-tier entry missed while bash handed the child
  byte-identical argv — a silent allow. The tokenizer now decodes `$'...'`
  (ANSI-C escapes included, so an encoded spelling resolves to the same bytes)
  and reads `$"..."` as a plain double-quoted word. (iss-2608221456463223)
- **The `local_username` redaction matcher folds case.** The hard-fail matcher
  for the caller's own login was built without the `(?i)` its home-path sibling
  carries, though the login is the last segment of that same home path, so on a
  case-folding filesystem a case variant of the login was neither redacted nor
  caught by the blocking residual scan and survived into the stored transcript.
  It now folds case; the system-directory exemption is lower-cased so the iss-31
  suppression still holds. (iss-2608221456469938)

### Fixed

- **The published AI-assistance disclosure rate was wrong by twenty-four
  points.** The site reported that 71% of commits disclose assistance; the
  figure is 95%. The numerator counted `Assisted-by:` trailer OCCURRENCES, so a
  commit naming two models counted twice; the denominator counted merge
  commits, which the forge writes and no convention asks to declare anything;
  and the residue was then presented as a disclosure gap. `Authorship` gains
  `authored`, `merges`, `assisted_commits` and `multi_trailer_commits`
  additively, so `record.json`'s `schema_version` is unchanged, and the
  excluded merge count is shown rather than silently subtracted.
- **`abcd site check` refused every page the documentation build writes.** The
  scanner faults on HTML comments, which the documentation theme emits, so
  `docs/**` never parsed — and before the gate was made fail-closed those pages
  dropped out of every check silently. The tree is excluded at the walk, which
  is the scope the gate already declared, and its `--json` report lists exactly
  the pages it examined.
- **A whole family of declared interface strings was invisible to the
  provenance gate**, which walked structs and strings but not maps, so the gate
  refused words `site-src/ui.json` plainly permits.
- **Inlined drawings lost their embedded images' dimensions.** The optimiser
  stripped `width` and `height` from every element rather than the root, so a
  drawing's embedded pictures rendered at their intrinsic size and were clipped
  to slivers.
- Citations on the references page rendered one character per line; the
  landing page's chapter rail, the roles table on a phone, the install tabs'
  jumping height and broken narrow-width strip, and uneven panel heights across
  every dashboard grid are all repaired. Contributor rows link forge profiles
  where a noreply address names one.

- **The release preview no longer hides the gate that refuses releases.**
  `abcd launch --dry-run` listed five gates and omitted `receipt_gate`, so
  it could report a clean bundle, a clean scan and a green smoke while the
  semantic-receipt gate that actually blocks the publish went unmentioned —
  an absent row reading as "no such gate". The preview now carries a
  `semantic-receipts` row in every state, reporting which receipts are
  recorded for the candidate commit and pointing at the runbook. It reports
  presence only and never a pass: `release.yml` owns the required-gates list
  and judges receipt validity, and a second copy of that decision in the
  preview would be exactly the false confidence this fixes
  (iss-2608231226342272).
- **The launch command page documents the whole release cut.** It described
  the three-step changelog flow and never mentioned the two host-run
  semantic passes, the receipts they produce, or the two-commit release
  branch the gate requires — so following the page end to end produced a
  release that tagged cleanly and then fail-closed. The ship flow now
  carries the semantic passes as first-class steps
  (iss-2608231226274000).

- **`abcd history capture` accepts what the hooks accept.** The verb read
  its operand through the 8 MiB JSON-operand cap while the SessionEnd path
  read through the 64 MiB transcript cap, so every transcript between the
  two was capturable automatically and unrecoverable by hand — the recovery
  verb bounded eight times tighter than the thing it recovers from, with no
  stdin workaround. Found refusing an ordinary 11.8 MB session during a
  backlog recovery. The caps themselves are unchanged and still refuse an
  over-cap file whole rather than truncating (iss-2608231029040602).
- **Session transcripts past a couple of megabytes are no longer dropped
  at exit.** `hook session-end` redacted the whole transcript in-line
  before writing, at roughly 0.7s per megabyte, and the host cancels a
  shutdown hook rather than wait for it — so the long, dense sessions most
  worth keeping were exactly the ones lost, silently, with the store unable
  to tell an uncaptured session from one that never ended. Capture is now
  split across the two hooks that can each afford their half: SessionEnd
  stages the raw transcript in one write, so its cost no longer scales with
  the transcript, and the next SessionStart redacts and stores it through
  the same fail-closed path. Nine of this repo's own ended sessions were
  absent from its store before this (iss-2608230817034768).
- **A session that ended but was not stored is now visible.** `abcd history
  staged` lists transcripts awaiting redaction — the outcome the store alone
  could never report, since an absent record spans "never ended", "ended
  before the store existed" and "ended and lost" alike. `abcd history drain`
  finishes a backlog without waiting for another session, and exits non-zero
  if anything could not be stored. A SessionStart drains a bounded number so
  it cannot stall the first prompt, and says out loud what it left
  (iss-2608210934566224).

- **The ideate record grill now sweeps id-less records.** Leg 2 of
  `/abcd:ideate` reads the research notes and the decision log alongside the
  id-bearing families, reporting a hit that rests on one in the `note` field
  of the nearest citable record — closing the blind spot where a standing
  verdict recorded in a research note was invisible to the leg that exists
  to prevent re-litigation (iss-2608230748418054; the root-cause decision on
  record-bearing ids for notes stays parked in that issue).
- **A mistyped `abcd intent` or `abcd capture` no longer files a record.**
  Both verbs take free text as their canonical create path, so `abcd intent
  nosuchthing` was swallowed as a draft title and `abcd capture nosuchthing` as
  issue text — each printing a created id and exiting 0, each leaving a durable
  file behind and, on the intent side, burning an id under the `max+1` allocator
  and leaving a record-lint `index_drift` blocker until the stray was noticed.
  The did-you-mean guard only ever caught a NEAR-miss of a real sub-verb, so a
  token resembling nothing fell straight through it. A lone bare word — one
  whitespace-free positional — is now refused on both verbs at exit 2 with
  nothing written, because `capture nosuchthing` and `capture resolve` are the
  same invocation shape and only the second happens to reach the dispatcher
  first. Prose is untouched: quoted text arrives as one argument carrying
  whitespace, an unquoted title as several, and both still file. The tree-wide
  sweep that asserts every parent refuses an unknown sub-verb at exit 2 had
  `capture` and `intent` on an exemption list — that exemption was the defect
  recorded as a design choice, and it is gone, so the two verbs are now held by
  the same detector as the rest of the tree. This closes the gap the
  unrecognised-input-never-writes principle was written about: its founding
  evidence is a misspelled `capture` sub-verb filing an issue when the user asked
  to resolve one, in the 2026-07-08 review. (iss-2608221328552172)
- **`abcd site build` and `abcd site check` agree on what a page may carry, and
  gate every page.** The build inlined an SVG's XML prolog, comment or CDATA
  verbatim while the emitted-page reader refused all three, so a normal exporter
  drawing made the build pass and the check refuse a page whose message named no
  asset; and a page that failed to parse dropped out of the page-walking gates,
  which then printed `ok` for a page they never examined, masking a real finding
  behind the parse fault. The build now refuses the prolog/comment/CDATA at the
  asset, and an unparsed page fails every gate. `LoadRepoMeta` also screens the
  repository address for an executable scheme (a `javascript:` address reached
  an `href` on every page), and the record export refuses a store id that
  collides with a typed record id. (iss-2608221456462677, iss-2608221456469558,
  iss-2608221456466438, iss-2608221457123924)
- **The adopter release scaffold no longer wedges a repo with no `internal/`
  tree.** The race leg hardcoded `go test -race ./internal/...` outside the
  abcd-only guard, so a bare adopter module failed every release verify run with
  `lstat ./internal/: no such file or directory`. The bare profile now runs the
  race leg over the whole module. The scaffold also folds a symlinked target
  leaf (an `ELOOP`, not `ErrNotRegular`) into the path-free non-regular reason,
  so its `--dry-run --json` no longer embeds an absolute path.
  (iss-2608221456597173, iss-2608221456599559)
- **`abcd capture list`/`status --json` no longer leak an absolute path in a
  skipped record's error.** The `skipped[].error` string carried the raw path
  beside the deliberately-relativised `skipped[].path`, in an exit-0 envelope
  the CLI error scrub never sees; it is now scrubbed at the same choke point.
  (iss-2608221456599229)
- **The history date walk reads non-ASCII record paths.** `git log` emitted a
  C-quoted, double-quoted path for a non-ASCII byte, so its key never matched
  the filesystem path and the record lost its dates; the isolated git
  invocation now sets `core.quotePath=false`. (iss-2608221457123924)
- **`abcd update` and `abcd history` no longer leak an absolute home path.** The
  update refusal detail and receipt (`target_path`) and the history record
  `path` field carried the developer-identity home root raw into their success
  and `--json` envelopes — which the CLI error scrub never sees — including the
  documented plugin-session refusal the plugin relays into agent chat. All are
  now redacted to `~` at the render boundary. (iss-2608220142158516)
- **`abcd ahoy` recognises a linked worktree or submodule.** Detection tested
  `.git` for dir-ness, so a worktree or submodule (where `.git` is a gitfile) was
  misclassified as an unmanaged folder: every gap detector was skipped and
  `ahoy install` exited 0 with a wrong "not a git repository" reason. It now
  tests existence, the last `isDir(.git)` holdout after iss-72. (iss-2608220136593438)
- **`abcd ahoy --json` omits the guard object for an unmanaged folder.** The
  guard-health field was a value serialised even when never computed, so an
  unmanaged folder reported four `false` guard facts (a broken guard) beside a
  resolved plugin root. It is now a pointer omitted for an unmanaged folder,
  matching the banlist sibling. (iss-2608220136597127)
- **The privacy scanner refuses a file that grows past the read cap.** The
  tracked-file reader read exactly the cap, so a file that grew past it between
  the stat and the read was scanned as a truncated prefix and reported clean; it
  now reads one byte past the cap and routes a grown file to the same
  not-scanned warning an over-cap file already takes. (iss-2608220144233519)
- **`abcd docs lint` exits 2 when the engine cannot run.** An engine or config
  fault returned a bare error mapped to exit 1 — the code a blocker finding uses
  — while `abcd lint` and record-lint exit 2 for the same fault; a CI gate keying
  on `>=2` read a docs lint that never ran as a findings-pass. The engine-fault
  path now exits 2 with a path-scrubbed message. (iss-2608220145356167)
- **`abcd update` fails closed on an unrecognised install shape.** The dispatch
  switch had no default, so a target kind it could not classify fell through to
  fetch-and-swap; the regular-file case is now explicit and every other kind a
  named refusal. (iss-2608220142154022)
- **`abcd adr-N` resolves an ADR file whatever its zero-padding.** Dispatch
  routed by a fixed four-digit filename prefix, so a differently-padded ADR file
  — lint-green and citation-resolvable, since those readers compare numerically —
  was reported not found. It now routes by the filename's numeric ordinal.
  (iss-2608220148289898)
- **Empty `--json` collections render as `[]`, not `null`.** `abcd spec`,
  `abcd intent`, `abcd memory`, and `abcd capture` emitted bare `null` for an
  empty collection, so a consumer iterating the value errored; they now emit an
  empty array, the invariant history list already held. (iss-2608220147106835)
- **Documentation corrections.** `commands/version.md` now notes that
  `install_mode` is omitted from the JSON when no abcd-owned PATH entry is
  resolvable; `AGENTS.md` and `CONTRIBUTING.md` record that the CI classifier
  stands the macOS leg, race lane, `zizmor`, `govulncheck` and smoke jobs down on
  a docs-only pull request (the merge-queue run still gates the merge with the
  full set); and `docs/requirements.txt` no longer claims a reproducibility its
  unpinned transitive dependencies do not deliver. (iss-2608220150154972,
  iss-2608220150152332, iss-2608220150152535)
- **The hook binary survives plugin updates.** The checksum-verified release
  artefact is now kept once in the plugin's persistent data directory and each
  fresh plugin root is provisioned from it by a re-verified copy, so a plugin
  update no longer re-downloads ~11MB and the first-hook window without a
  binary shrinks from once per plugin update to once per released binary. The
  `abcd` command on PATH is now a regular file abcd owns and refreshes — never
  a symlink into a directory the plugin update lifecycle deletes — recorded
  with its hash in the data directory's `path-entry` file; a legacy symlink is
  healed to an owned copy by `abcd ahoy install`, and `abcd ahoy uninstall`
  removes the copy and its record. Every promotion out of the cache re-verifies
  the artefact against its recorded SHA-256 and refuses loudly on a mismatch;
  a harness that provides no persistent data directory degrades loudly to the
  previous per-root fetch. The version-skew notice is now computed against the
  live plugin root at render time, so it stays truthful when one cached binary
  serves many roots. (itd-132 / spc-35; iss-2608210934566221,
  iss-2608210934566222)
- **The lifeboat coverage render neutralises terminal-control sequences from an
  untrusted report.** A coverage report is a cross-repo artefact, and its
  `status`, `tier`, `tiers_present`, and section-name fields are bare strings
  with no enum validation on the render path, so a crafted report replayed a raw
  ANSI escape or bidi override on the operator's terminal — only the repository
  name was sanitised. Both the per-repo and cross-repo renders now pass every
  repo-derived string through `termsafe`, with column widths computed from the
  sanitised strings. (iss-361)

- **`termsafe` masks the modern zero-width characters, not only the deprecated
  ones.** The sanitiser masked the BOM/ZWNBSP (`U+FEFF`) but not its
  Unicode-designated successor `U+2060` WORD JOINER, nor the `U+2061`–`U+2064`
  invisible operators or `U+00AD` SOFT HYPHEN, so those default-ignorable
  characters passed through every render surface and two distinct byte strings
  could display identically. They are now masked. (iss-366)

- **`abcd capture` accepts the live spec namespace in `related_specs`.** The
  field was validated against the retired `fn-N` namespace, so linking a real
  spec (`spc-N`) was rejected and the field was unusable — the `fn-` prefix was
  itself renamed to `spec` and is a banned token elsewhere. The validator now
  accepts `spc-N`. (iss-364)

- **Two user-facing command docs corrected.** `/abcd:lint` and
  `/abcd:prepare-this-repo` enumerated the conventions the binary checks as five,
  omitting `identity-positioning` — a shipped default rule the same
  prepare-this-repo flow arms (iss-363); and `/abcd:launch` documented a
  top-level `files` count in `--dry-run --json` that does not exist, when the
  file list is the `bundle.files` array (iss-367).
- **`abcd update` completes a chosen update in one verb.** It fetches the
  named release (or resolves the latest, naming the tag before acting),
  verifies the platform binary against the same release's `checksums.txt`
  over a pinned transport (no proxy or CA overrides from the environment,
  redirects only onto the release origin's own hosts), and swaps the
  PATH-installed copy atomically, printing a receipt with origin, tag,
  digest, and old→new versions. A plugin-root binary, the dev shim, a
  stranded entry, a Homebrew-owned install, and any file abcd cannot prove
  is its own are refused loudly, each naming its remedy. Nothing ambient
  changes: this verb and `version --check` remain the only two paths to the
  release origin, each only when invoked. (itd-130)
- **`abcd capture` mints collision-proof record ids.** A captured issue's id is
  now timestamp-numeric — `iss-<yymmddHHMMSS><4 random digits>`, a UTC second
  stamp plus a uniform random suffix — so two agents minting at the same
  instant on different branches produce different ids with no coordination, no
  network, and no registry; nothing is ever renumbered, and existing
  sequential ids stay exactly as minted. The id grammar is unchanged
  (`iss-[0-9]+`), so listing, resolution, promotion, dispatch, and release
  cuts hold as before; the capture result no longer carries the max+1 era's
  `mint_warning` degrade note, since the mint consults no refs. (itd-114,
  spc-33, adr-45; resolves iss-330)
- **The docs-lint/record-lint config read is guarded like its `.abcd/*.json`
  siblings.** `abcd docs lint`, `abcd lint`, `abcd docs cite refresh`, `ahoy`,
  the session hooks, and `record-lint` read `.abcd/docs-lint.json` /
  `.abcd/record-lint.json` with a raw, unguarded read, so a committed config
  symlink to a FIFO wedged those verbs, a `/dev/zero` target exhausted memory,
  and an out-of-repo symlink target ran the whole ruleset from a file the
  repository does not own. The read now uses the shared guarded primitive
  (`O_NOFOLLOW`, regular-file check, non-blocking open, size cap), matching
  `guard.Load`/`rules.Load`. (iss-2608211132061930)
- **Over-cap stdin operands are refused whole, not truncated.** The `-`
  (stdin) transport for `ideate record --verdict-json`, the lifeboat lesson and
  synthesis payloads, and `history capture` read exactly the byte cap, so an
  over-cap payload was silently cut into a prefix while the file transport
  refused it — and on `history capture` the truncated transcript was stored
  under a sha256 idempotency key computed over the prefix. All four now refuse
  an over-cap payload whole. (iss-2608211134281912)
- **`abcd adr-N` resolves an ADR whose id is quoted, zero-padded, or
  case-shifted.** The dispatch confirmed the frontmatter id byte-for-byte while
  record-lint and the citation resolver treat `adr-0012`, `"adr-12"`, and
  `ADR-12` as one handle, so a present, lint-green ADR (or a padded invocation
  like `abcd adr-0003`) was reported absent. The confirm now compares parsed
  handles and renders the canonical id. (iss-2608211140410761)
- **The record-id lint rules key every keyspace canonically.** The delivery-state
  drafts-citation gate, the spec-intent existence and supersession lookups, and
  the spec-id uniqueness backstop keyed on the raw id spelling, so a zero-padded
  intent or spec id could slip a gate open or false-block a valid link. Every
  key and lookup now canonicalises the id. (iss-2608211139076040)
- **The README front page reflects the shipped toolchain and mint scheme.** The
  Go badge advertised 1.25 (the retired version) and `abcd capture` was still
  described as minting "the next free id", the abolished max+1 protocol; both
  corrected. (iss-2608211143184945, iss-2608211143185943)
- **`abcd launch --dry-run` output cannot be corrupted by a committed filename,
  and no longer leaks an absolute path.** The refusal-reason lines were printed
  unsanitised, so a repo filename carrying raw terminal escapes (a
  control-char-rejected path carries its own bytes) reached the terminal and any
  CI log; each reason now passes through the terminal sanitiser like the citation
  line beside it. Separately, when a pinned manifest was unreadable the lockstep
  detail embedded a raw absolute path — and the dry-run report is a success
  envelope that never passes the error-surface path scrub — so the
  developer-identity root leaked into the report and its `--json`; the path is now
  stripped at the read, leaving the named cause.
  (iss-2608211432258689, iss-2608211432257954)
- **`abcd lint` fails closed when a rule cannot run.** A stat that hit a symlink
  loop, an unreadable tracked file, or a git-index fault returned an engine fault
  that mapped to exit 1 — the code the documented Conftest tri-state reserves for
  "warnings only" — so a CI gate keying on exit `>=2` read a lint that never ran
  as an advisory pass. An engine fault now exits 2 (the tri-state's "any error").
  (iss-2608211432258975)
- **`abcd launch scaffold` derives the right default branch from a linked
  worktree.** `deriveBranch` assumed `.git` was a directory, so in a worktree or
  submodule (where `.git` is a gitfile) both ref reads failed and the fallback
  branch `main` was stamped into the generated release workflows — leaving the
  release gate silently inert on a repo whose default branch is not `main`. It
  now resolves the gitfile, reading `HEAD` from the worktree gitdir and
  `origin/HEAD` from the shared `commondir`. (iss-2608211432254405)
- **The intent verdict operand is read through the guarded primitive.**
  `intent audit ingest --verdict-json` used an `Lstat`-then-`os.ReadFile` pair
  whose comment wrongly called the window benign; `os.ReadFile` follows a symlink
  swapped in after the `Lstat` and ignores the pre-checked size. It now reads
  through `fsutil.ReadGuarded` (`O_NOFOLLOW` + regular-file + cap in one open),
  the last CLI operand reader to join the shared primitive.
  (iss-2608211432389181)
- **The `history` rootSHA diagnostic names both accepted widths.** A rejected
  rootSHA was told it must be a 40-char SHA though the validator also accepts a
  64-char SHA-256 root; the message is now a shared const beside the regex naming
  both widths. (iss-2608211432384430)
- **Three user-facing docs corrected.** The install guide overstated that every
  non-start hook self-bootstraps, when SessionEnd deliberately never downloads
  (a fetch there would race shutdown and lose the transcript); `commands/memory.md`
  named the citation field `source.class` where the JSON key is `source_class`;
  and `commands/ahoy.md` omitted the ` (shadowed on PATH)` `install_mode` suffix.
  (iss-2608211432384091, iss-2608211432389477, iss-2608211432389791)
- **Record cross-references reconciled.** Seven record links carried a display
  path that did not resolve from the containing file (the href did), two
  backticked bare paths named directories that do not exist, `itd-26` gained the
  reciprocal `related_rfcs` for `rfc-1`, and the `.abcd/work` tier roster in
  `AGENTS.md` and `.abcd/README.md` now names the issue ledger, reviews charter,
  and ruleset mirror that also live there.
  (iss-2608211432489481, iss-2608211432489288, iss-2608211432482363, iss-2608211432483805)
- **The command guard recognises shell redirection operators.** The tokenizer
  knew the compound and grouping operators but not `>`, `>>`, `<`, `>&` and
  their kin, so a redirection glued to a token — `git push --force>/dev/null` —
  mutated the flag and the blocker missed, a silent allow, and a leading
  redirection displaced the command and degraded a Tier-1 block to a warn. A
  redirection now terminates the word and its target is dropped, so every glued
  and leading form blocks again. (iss-2608211849467013)
- **The record/docs lint reporting and glossary walks stay inside the
  repository.** Both read a cloned-repo-controlled config path (the `roots` and
  `glossary_dir` fields) with an unguarded `os.ReadFile` while the citation
  collector guards the same class, so a committed lint config could point either
  outside the tree — or a committed symlink leaf resolve outside it — and the
  lint read, followed, and reported a file the repository does not own. Both now
  run through the same containment and guarded-read stack; the remaining
  config-derived record reads in the package are tracked for a follow-up sweep.
  (iss-2608211849463840, iss-2608211914592726)
- **`no_git_metadata` sees comment-led records.** A record whose frontmatter is
  preceded by a leading attribution comment yielded no fields to the shared
  scanner, so a git-inferable metadata key there slipped the blocker entirely.
  The lint now reads past the comment. (iss-2608211849461061)
- **Citation staleness is timezone-stable.** The age arithmetic took each date's
  local calendar day, so the 180-day boundary — and, under the release gate, the
  citation-overdue blocker — depended on the maintainer's timezone. Both ends are
  now converted to UTC before the date is taken. (iss-2608211849466878)
- **The attribution gate accepts CRLF pull-request bodies.** The trailer and
  human-only presence checks are line-end-anchored over a class excluding the
  carriage return, so a web-UI pull-request body — which arrives CRLF — false-red
  a correct `Assisted-by:` trailer on the required check. The gate now normalises
  line endings before every rule. (iss-2608211849468791)
- **`abcd identity init` exits 2 on a fault.** A structural fault mapped to exit
  1 — the code a rendered refusal reserves — while init renders nothing on that
  path and its sibling verbs use 2. (iss-2608211850070541)
- **`abcd history list --json` emits `[]` for an empty store.** An empty store
  marshalled to bare `null` while the command doc promises an empty list.
  (iss-2608211850070318)
- **The lifeboat probe refuses a file that grows past its read cap.** The read
  sized with an fstat then read exactly the cap, so a file that grew in between
  was silently truncated to a prefix rather than refused. (iss-2608211850074600)
- **The install guide describes the persistent provisioning cache.** The provisioning
  section still described a download on every plugin update and a `.binary-meta`
  remedy that is a no-op on a cache-provisioned root; both now describe the
  shipped persistent per-plugin cache. (iss-2608211849580624)
- **The contributing guide scopes the fenced-quotation carve-out to the body.**
  The gate strips fences on the pull-request-body arm only, but the guide granted
  the carve-out for commit messages too; the guide now says a commit message is
  read verbatim. (iss-2608211849582190)

### Changed

- **The record's navigation reads in one order** — Dashboard, Foundation, Work,
  Relationships, Health — with Contributors and References at the end.
  `Foundations` is now `Foundation`, and the genealogy moves into the
  dashboard, folded, rather than holding a page of its own.
- **The dashboard's counts lead somewhere.** Each tile links the page that
  reads that store, anchored at the store itself; a store whose page the build
  did not write keeps an inert tile rather than a dead link.
- **The release-cadence panel is removed**, and the per-day commit history that
  fed it with it.
- **The relationship chart tells its two encodings apart**: colour is what kind
  of record, border is what state it is in, and each is listed in its own
  block. Disciplines carry their own colour, their own filter chip and their
  own word on a record card, rather than being coloured as one thing and
  labelled as another.

- **Released binaries build on Go 1.26.** Go 1.25 has left the support window,
  so the toolchain moves to the current 1.26 line (1.26.7) in lockstep across
  the `go.mod` directive, the CI pins, and the release workflow's pin via the
  scaffold substitutions — `govulncheck` scans clean on the new line. (iss-329)

### Fixed

- **A hostile source repo cannot inject terminal escapes through `disembark
  plan`.** The dry-run render printed planned file paths raw while the same
  view already sanitised the source name and omission lines, so a crafted
  filename carried C1/bidi runes to the operator's terminal. Every path in the
  render now passes the terminal-safe sanitiser. (iss-382)
- **The transcript history store's read path is guarded.** `history list` and
  `history show` read records from the cross-repo store under HOME with a raw
  read while the write path was fully hardened, so a planted symlink was
  followed and a FIFO wedged `history capture` under the store lock. Both reads
  now use the guarded primitive (no symlink follow, no blocking open, a size
  cap). (iss-383)
- **A committed citation baseline cannot smuggle escapes through the lint
  gate.** The baseline validator sanitised the final URL but echoed the entry
  key and the other field values raw into a refusal that reaches the terminal,
  so a hostile entry could replay ESC/bidi/zero-width through the blocking
  docs-lint gate. Every echoed value is now sanitised. (iss-384)
- **`abcd launch scaffold` pins the adopter's Go toolchain.** The generated
  release workflow carried a floating `go-version` (the go.mod patch was
  stripped), so an adopter shipped binaries built on whatever patch a runner
  resolved on release day. A patch-pinned `go.mod` now scaffolds that exact
  toolchain. (iss-386)
- **`/abcd:version` names every network-touching verb.** Its guidance claimed
  only `version --check` and `update` reach the network; `docs cite refresh`
  and `memory ingest <url>` do too. The enumeration is corrected. (iss-385)
- **`record-lint` catches a zero-padded record-id collision.** The
  id-uniqueness backstop keyed on the raw filename, so a hand-added
  `iss-0100-*.md` beside `iss-100-*.md` read as two distinct ids and slipped
  through. It now keys on the canonical id, matching the resolver. (iss-392)
- **`ahoy install` heals the PATH entry a plugin update strands.** The entry
  pointing into a deleted previous plugin cache dir classified as a foreign
  occupant — never healed, refused by `ahoy uninstall` against the dangling
  gap's own fix hint. Ownership now extends to exactly that shape, one
  predicate serves detection, install, and uninstall alike, and `--dev`
  cannot rewrite a stranded entry past a declined approval. (iss-345)
- **A redirect cannot smuggle hidden runes into the citation record.** The
  final URL a fetch ends at is redirect-controlled, and `encoding/json`
  escapes neither C1 nor bidi/zero-width runes, so a hostile Location query
  could land a terminal escape or Trojan-Source override raw in
  `docs cite refresh --json` and the committed baseline. The fetch boundary now
  percent-encodes them losslessly and the baseline validator refuses them from
  any producer. (iss-359)

- **`guard check` reports every matched entry.** The human report assumed the
  winner led the match list, so a synthetic block over registry warns dropped
  the matched warn entry and echoed the winner twice; non-winners are now
  selected by id. (iss-346)

- **Session end refuses a symlinked or growing transcript.** The hook-supplied
  transcript path was the one guarded read left off `fsutil.ReadGuarded`: a
  planted symlink was followed into the history store, and a file crossing the
  cap mid-read stored a silently truncated prefix. Both are refused whole now.
  (iss-347)

- **An over-cap hook payload names the cap.** The hook readers truncated at the
  limit and blamed the host for the resulting severed JSON; they now read one
  byte past the cap and say what actually happened, on the prompt router and
  the guard hook alike. (iss-201)

- **The URL guard blocks CGNAT and the other reserved IPv4 ranges.** Go's
  `IsPrivate` covers RFC 1918 + ULA only, so 100.64/10 — live internal
  addressing on Tailscale tailnets and carrier networks — passed every
  predicate; the RFC 6890 table closes the class and the NAT64/6to4 unwrap
  re-checks it. (iss-356)

- **`abcd lint` says when the privacy scan skips a file.** A tracked textual
  file over the 4 MiB cap was skipped silently and the repo reported
  conforming; the skip is now a warn naming the file, while oversize binary
  assets stay quiet. (iss-356)

- **`capture resolve --commit` accepts a SHA-256 repo's 64-hex sha.** The shape
  check stopped at 40 chars, refusing a legitimate resolution the receipt gate
  already accepts. (iss-356)

- **The CLI help states what ships.** Bare `abcd`'s help now declares the
  record-id positional (`abcd iss-N` describes a record) that shipped in
  v0.6.0 but appeared on no CLI discovery surface (iss-348); `launch`'s
  summary says `--dry-run` is required rather than reading as optional, and
  `guard check`'s gap list discloses the backtick-substitution limit the
  package map says it states. (iss-356)

- **The terminology crosswalk states the shell guard's real safety property.**
  The Guardrails row listed the pre-tool-use guard among fail-closed gates —
  the opposite of its deliberate fail-open-loud design — on the page written
  for an evaluator. (iss-349)

- **The README promises the PATH hint from the verb that prints it.** After
  the copy one-liner install, bare `abcd ahoy` never reports the off-PATH gap
  the README claimed; `ahoy install`'s reachability note is what prints the
  one-line fix. (iss-350)

- **GitHub-handle redaction fires regardless of the remote's letter case.** The
  remote-URL parser matched the `github.com` host case-sensitively, so a
  hand-typed mixed-case remote (`git@GitHub.com:…`) left the derived username
  empty and the `github_username` redaction kind was never armed — the caller's
  handle survived `abcd history capture` redaction and the launch/pack PII scan.
  The host match is now case-insensitive, matching its sibling patterns. (iss-339)

- **`abcd history show` neutralises terminal-control sequences in a stored
  transcript.** The transcript body is untrusted input, and capture redacts only
  secrets and home paths, so an ESC/CSI/C1/bidi sequence in ingested content
  replayed raw on the reader's terminal. The human render now passes the body,
  and the metadata fields the read path does not re-validate, through `termsafe`
  while preserving the transcript's line structure. (iss-340)

- **The lifeboat read no longer hangs on, or trusts, a swapped file.** `embark`
  vetted a file with `Lstat` then opened it separately, so an entry in an
  untrusted lifeboat swapped for a FIFO blocked the open indefinitely, and an
  in-root symlink was read in place of the vetted file. The read now routes
  through the guarded primitive (`O_NONBLOCK`, fstat-on-descriptor, `os.SameFile`).
  (iss-341)

- **`abcd disembark probe`/`plan`/`pack` no longer hangs on a planted FIFO.** The
  probe listed a directory's entries with a blocking open, so a FIFO named where
  an adapter expects a directory (for example `docs`) hung the command over an
  untrusted target repository, with no race required. The listing open is now
  non-blocking, matching the probe's file reads. (iss-342)

- **Two user-facing command docs corrected.** `/abcd:prepare-this-repo` located
  the record at a path and level count that predate the command-file flattening,
  sending an agent one directory above the repository root (iss-343); and
  `/abcd:lint` presented the `abcd-lint:allow` line waiver as applying to any
  finding when only `privacy-hygiene` honours it (iss-331).

- **`abcd lint` privacy-hygiene no longer hard-fails on ordinary committed
  content.** A relative path segment or a URL path that merely contains `home/`
  or `Users/` — a route directory, an import path, a docs URL — tripped the
  rule at hard-fail severity because it lacked the leading-boundary predicate
  its scanner twin already carries; the rule now requires the match to begin a
  path (iss-305). In the same rule, the Windows arm of the absolute-path
  pattern is now case-insensitive, so a lowercase `c:\users\<name>` leak is
  caught — the POSIX arm deliberately stays case-sensitive, since folding it
  would flag ordinary API-route text (iss-308).

- **Redaction no longer misses an address glued to a word character.** The
  scanner's IPv4 and MAC patterns ended in an ASCII word boundary that a
  fixed-length, pure-word-char token can never satisfy before another word
  char, so `192.168.1.44_gw` or `a4:83:e7:11:22:33_eth0` was silently dropped <!-- abcd-lint:allow -->
  from a hard-fail redaction path. The trailing boundary is gone, with a
  compensating truncated-number guard keeping dotted version strings and
  four-digit tails silent — measured zero added false positives. (iss-307)

- **`abcd guard` no longer claims a warn it does not raise.** The 0.6.0 note, a
  code comment, the CLI help's scope text, and the pinning test all said
  `python -c` and `perl -e` get a loud warn; the shipped behaviour is a silent
  allow — a non-shell interpreter's payload is one opaque token the Tier-2
  fail-safe never lands on, and a loud warn for it is a recorded design
  target, not yet implemented. Every surface now states the silent allow, and
  the pinning test asserts the actual allow posture (with a shell-tokenizable
  fixture that would block if the language were wrongly folded into the shell
  family), where it previously asserted only "not block" and so pinned
  nothing. No behaviour change: only the false claim is removed. (iss-315)

- **The attribution-gate corpus is hermetic against the ambient git
  environment.** Every scratch-repo command in its harness is `git -C`, but an
  inherited absolute `GIT_DIR` overrides `-C` — the harness would have
  committed to and hard-reset the ambient repository while reporting
  all-green — and an inherited `commit.gpgsign` could break the scratch
  commits and skew every case. The ambient git environment is neutralised
  before the first git call, and a scratch commit that cannot be created now
  fails loudly. (iss-313)

- **The SessionEnd hook no longer downloads the binary at exit.** SessionEnd
  carried the same bootstrap salvage as the other hooks, but it fires exactly
  when the session is going away and the host cancels a slow hook rather than
  wait — so after a plugin update landed a fresh binary-less cache dir,
  update-then-quit exited through a blocking ~11 MB download, the hook was
  cancelled mid-flight, and the session's transcript capture was silently
  lost. The hook now runs the plugin-root binary if present, falls back to an
  `abcd` on PATH, and otherwise says in one line that the transcript was not
  captured — no network work at session end. (iss-2608210934566223)

## [0.6.1] - 2026-08-20

### Fixed

- **Releases build on the patched Go toolchain.** The release workflow's Go version floated at the minor — resolving to a toolchain carrying four standard-library vulnerabilities fixed upstream — while ci scanned green on the patched one; the scaffold substitutions and the committed workflow now pin the patched toolchain in lockstep, held identical by the self-scaffold parity test. (iss-289)
- **`abcd guard` no longer allows a blocker hidden behind a value-taking short-flag cluster.** An exec-string verb whose payload flag sat in a cluster after a value-taking flag (`script -Tc out.txt -c '< blocker>'`, where `-T` takes `c` as its value) was mis-read as `-T -c`, resolved a bogus payload, and switched the Tier-2 fail-safe off for the segment — so the real `-c` command reached neither tier and was silently allowed. The cluster reader now consults the verb's value flags and declines such a cluster, letting the scan find the genuine payload flag. (iss-291)
- **Release-tag and changelog version parsing rejects an out-of-range component.** `ParseSemver` discarded the integer parser's range error, so a version component wider than the platform int clamped to its maximum — colliding distinct versions and wrapping negative on the next bump. It now returns the error, matching the guard already shipped for spec ids. (iss-293)
- **Wording corrected in two user-facing surfaces.** The `abcd version --check` flag help no longer claims to be "the only command that touches the network" (three verbs can fetch; the network model is recorded), and the README onboarding section describes the shipped facilitator flow with its discovery-ingest and Socratic-interview automation marked as a design target rather than a present capability. (iss-294, iss-295)
- **The development record catches up with its own releases.** The hand-maintained ADR index gains the records it omitted and the rulesets README counts all eight required checks; the v0.6.0 verb renames are swept out of their last present-tense stragglers in the roadmap and brief; the brief's broken and stale intra-record deep links, its phantom internals chapter, and the persona glossary's contradiction of the by-role selection rule are all corrected. (iss-296, iss-297, iss-298, iss-299, iss-300)

## [0.6.0] - 2026-08-19

### Breaking

- **The lifeboat verdict says what it is.** `abcd disembark oracle` is now `abcd disembark review`, its flag `--oracle-json` is `--review-json`, and the verdict artefact moves from `audit/oracle-<manifest12>.{json,md}` to `review/review-<manifest12>.{json,md}` (the `audit_path` key in the JSON envelope is now `review_path`). The `lifeboat-oracle` agent becomes `lifeboat-reviewer`. The verb emits family-1 change-judgement verdicts (`SHIP`/`NEEDS_WORK`/`MAJOR_RETHINK`) — a *review* in adr-40's vocabulary — and the planning investigation found it never invokes the oracle seam at all, so naming it for that seam claimed something untrue and collided with the reserved `/abcd:oracle ask`. **The seam itself is untouched**: adr-25 stands, `oracle` remains the model-access seam's name, `ahoy install --oracle-backend` is unchanged, and the `oracle_review` task-class token stays. A re-run over a lifeboat reviewed before this release replaces cleanly — it writes the new artefact, removes that manifest's stale pair, and prunes `audit/` if empty, never touching another manifest's files. Verdict logic, the enum gate, cite-or-be-dropped, and attestation stamping are behaviour-frozen. (itd-125, spc-30; adr-40 §5 amended in place)

- **The conformance check calls itself lint.** `abcd audit` is now `abcd lint` (and `/abcd:audit` is `/abcd:lint`): the verb applies deterministic rules about a repo's form, which the record's vocabulary names a *lint*, and the `audit` name returns to its reserved seat — itd-16's hash-chain fidelity surface (adr-40). The tri-state exit contract (0 clean / 1 warnings only / 2 any error), the rule set, and the JSON envelope are unchanged; the conformance core moves to `internal/core/repolint`. The privacy waiver's current spelling is `abcd-lint:allow`, and every committed `abcd-audit:allow` line stays honoured forever. **Managed repos:** re-download the binary, and re-run `prepare-this-repo`/`launch scaffold` where a repo's own instructions or CI referenced `abcd audit`. (itd-124, spc-29; the lint-engine merge question is iss-251)

- **The intent audit says audit.** `abcd intent review` is now `abcd intent audit`, and `intent review ingest` is `intent audit ingest`: the verb emits family-2 promise-vs-reality verdicts (`MET`/`NOT_MET`/…), which the record's own vocabulary rules an *audit*, not a review (adr-40). The `intent-fidelity-reviewer` agent renames to `intent-auditor` with it. Clean break, no alias: the old spelling is refused (with the successor named) and never swallowed as a free-text intent create. Stored artefacts are format-frozen — the `abcd-review:` audit-note markers, the `abcd/intent-fidelity-verdict/v1` payload type, and every previously ingested verdict remain valid; only the verb, the agent, and the code identifiers move. (itd-123, spc-28)

### Added

- **An external pull request needs two invited reviewers.** A required check
  (`external-review`) holds any pull request whose author is not an invited
  collaborator until at least two collaborators of role triage or above have
  approved it; a collaborator's own pull request passes trivially, and the
  check runs the base repository's own logic so a fork cannot edit it green.
  Ledger issue captures land through pull requests and inherit the rule.

- **The contribution surface tells the truth about its gates.** `CONTRIBUTING.md`
  reflects the public repository: inbound = outbound MIT with no CLA and no DCO,
  issue-first intake with a per-author volume cap, the merge queue, the
  code-owner-reviewed publish surface, and the fact that the shipped hooks are
  per-machine opt-in (`git config core.hooksPath .githooks`) rather than
  self-installing. The attribution rules now state that the `Assisted-by:`
  trailer stands on its own line, and cite the kernel's
  `coding-assistants.rst` as the convention's shared design. `SECURITY.md`
  routes vulnerability reports to private reporting (with an issue-template
  contact link doing the same), and a pull-request template carries the
  disclosure line every PR body needs.

- **The documentation renders as a site.** `mkdocs.yml` builds `docs/` — the
  single source of truth — into a disposable HTML site (Material theme, pinned
  in `docs/requirements.txt`): any static-site host runs
  `pip install -r docs/requirements.txt && mkdocs build` and serves `site/`.
  Directory-style links in the docs pages became explicit file links so every
  page resolves both on the repository host and on the rendered site; the
  generated `site/` output is gitignored, never committed.

- **The surface registry can no longer wave its hands.** Every surface file under the brief's `04-surfaces/` carries a machine-checked `## Sub-verbs` table recording two facts per verb — its adr-40 bucket (`lint` / `review` / `audit` / `gate`, or `—` for a non-assessment verb) and whether it exists (`shipped` / `staged`) — and the `surface_coverage` record-lint rule gains a sub-verb pass that checks every row against the committed command-tree snapshot in both directions: a `shipped` row must be registered, a `staged` row must not be, a registered sub-command must have a row, and a sub-command-bearing verb cannot hide without a table. Exemptions (host-delegated surfaces, operator-internal verbs, the bare command) are explicit config, never silent skips; a duplicate table heading and a malformed row are findings too. The bucket enum is registered as reserved vocabulary, closed and PR-to-extend, and every sub-verb now has one machine-checked home that a stale prose claim can be corrected against. (itd-122, spc-27; closes iss-246)

- **Type the id, get your next move.** `abcd <id>` dispatches on any record id — `iss-N`, `itd-N`, `spc-N`, `adr-N` — and reports, strictly read-only, what the record is, its links, and the concrete next move for its lifecycle state: a draft intent points at the planning interview, a planned one at its spec body or at implementation (the `intent ready` checks decide), an open issue at `capture promote`/`resolve`/`wontfix`, a promoted one at the intent it graduated into, and decisions are read. Bare `abcd` answers *what can I do*; `abcd <id>` answers *what is this*. Any other positional stays on the unknown-command path unchanged, and every recommended verb is pinned to the live command tree by a test, so a future rename breaks the build instead of shipping stale advice. (itd-121, spc-26)

- **A resolved issue points at what fixed it.** `abcd capture resolve` gains optional provenance flags — `--intent itd-N`, `--spec spc-N`, `--commit <sha>` — that write the structured `resolved_by` pointer the schema has modelled all along, in the same atomic transition as the resolution note and impact. Ids must exist in their record store; the sha is shape-checked only; an unknown or malformed value refuses the whole resolve and writes nothing. Without the flags the record stays byte-identical to a plain resolve. `wontfix` is untouched — a non-action points at nothing. (itd-120, spc-25; the `resolved_by` half of iss-245)

- **`abcd guard` no longer waves through a hazard reached by a launcher it does
  not recognise.** `nice git push --force origin main` exited 0 with no output,
  and so did nine other spellings — `setsid`, `flock`, `stdbuf`, `chroot`,
  `busybox sh -c`, `su -c`, `runuser -c`, `script -c` — because the matcher
  stepped a hand-maintained list of programs that launch other programs, and
  anything not on that list simply *became* the command. Nothing matches a
  command called `nice`, so the verdict was a confident allow. **That list can
  never be complete**: any binary that execs its arguments belongs on it, the
  ones that matter grant no privilege so no security catalogue lists them, and a
  repository adds one with a line in a Makefile. So it stops being what stands
  between a hazard and a silent allow. When nothing matches a segment, the
  matcher now re-runs from each later command position, and a hazard found there
  is a **loud warning** — never a refusal, because an unknown program is not
  proof that it runs the rest of the line, and `rg git push --force docs/` is a
  search. Naming the launchers is still worth doing and fourteen are now named,
  which turns each warning into a precise refusal that teaches the safe form; the
  point is that being incomplete no longer costs silence. Four verbs that carry a
  command *string* — `su`, `runuser`, `script`, `flock` — are read too, in every
  documented spelling including the long ones. **What this does not change:** a
  hazard quoted as text is still not a hazard, ordinary commands are unaffected,
  and the guard is still a mistake filter rather than a boundary — see below.
  (adr-42, iss-272)

- **The guard's own limits are on the record, and so are the sources that
  settled them.** ADR-42 rules the hazard guard's parse layer a *mistake filter*
  rather than a security boundary — it catches accidents and casual evasion by a
  cooperating agent, and anything needing a real boundary needs an
  execution-layer control behind it. **Nothing in the guard's behaviour or its
  own documentation changes yet** — what lands here is the decision, the evidence
  behind it, and credit; saying it on the guard's own surfaces is the first thing
  the implementation builds. `ACKNOWLEDGEMENTS.md` gains five § Inspirations
  entries for the precedents that shaped it — one agent harness's permission and
  sandboxing model, another's command-denylist failure, a third's
  sandbox/approval split, GTFOBins' shell/command taxonomy, and sudo's `NOEXEC` —
  with the full source list registered in the design record. (adr-42, iss-272)

- **An issue graduates into an intent without retyping.** `abcd capture promote <iss-N>` is the native verb for step 2 of the record walk: one invocation mints an intent draft — slug reused from the issue, body carrying a by-id pointer to the issue rather than a copy, `promoted_from: iss-N` in its frontmatter — and stamps the issue's `promoted_to` with the minted `itd-N`. Promotion works from any status folder and never moves the issue, a second promote is refused with the existing `itd-N`, and a stamp failure after the mint names the orphan draft and its repair: `capture promote <iss-N> --intent <itd-N>`, the stamp-only mode that links an existing draft instead of minting. (itd-119, spc-24; the `promoted_to` half of iss-245)

### Changed

- **The repository lives at `Partnermedia/abcd`.** The repo transferred from
  the product thinker's personal `abcd-cli` repository to the Partnermedia organisation and dropped the `-cli`
  suffix; the Go module path, install one-liner, marketplace add command, and
  plugin metadata all follow (`github.com/Partnermedia/abcd`). Every old URL —
  clones, plugin installs, release downloads — keeps working through GitHub's
  redirect, but new work should reference the new path.

- **A human stands between merge and publish.** The release job runs in the
  `release` environment, which carries a required reviewer: a push to `main`
  that cuts a release now pauses as a pending deployment until a maintainer
  approves it, instead of publishing on the merge alone. Rehearsals
  (`workflow_dispatch`) are unaffected — they publish nothing and gain no gate.

### Fixed

- **The launch scan no longer mistakes the caller's public handle for a real
  name on an org-owned repository.** The `real_name` suppression compared
  `user.name` only against the remote URL's owner, so transferring a repo to an
  organisation turned the caller's own GitHub login into hard-fail findings
  that blocked the launch. The suppression now also recognises the login
  embedded in the caller's `users.noreply.github.com` address (both its forms),
  which travels with the caller whatever the remote's owner is. A name that
  does not match that login still scans as a real name. (iss-283)

- **`abcd guard` no longer misses a force-push behind an unlisted git global option.** The six git entries listed the global options that consume the following token so the matcher could step over them and find the subcommand — but the list named seven and was wrong about which — two take no value at all, while three genuinely value-taking globals were missing. `--attr-source <tree>` (git 2.40+) and `--config-env <name>=<var>` were absent, so their value was read as the subcommand: `git --attr-source HEAD push --force origin main` performs the identical forced update and was silently **allowed**, as were `--no-verify` commits and `reset --hard`. Every git blocker was bypassable by the same prefix, and only the separate-token spelling evaded — the glued `--opt=value` form was already skipped as an ordinary flag. A third, `--shallow-file`, was missing from the fix's own first cut and is a live force-push bypass in its own right — it has been in git since 1.9 and is absent from `git --help`, as are the other two. All three are now listed on all six entries. The test no longer *asserts* the list is complete: it **re-derives the classification from the git on the machine**, probing whether git reads the next token as the subcommand, and treats an unrecognised flag as value-taking so an unclassifiable option demands listing rather than being ignored. The earlier shape — a hard-coded size plus a superset-tolerant membership check — read as authoritative while being unable to notice a missing member, and duly certified a list containing a live bypass. (gh-299)

- **The attribution gate can be written about again.** Its banned-footer and co-authorship rules are anchored to line start so prose quoting them mid-sentence stays documentation — but a fenced code block, the natural way to show a literal shape, was refused exactly as a real footer would be, and the change that tightened the rule tripped over this in its own pull-request body. A fenced block is quoted material rather than the document's own voice, so it is now removed before any check runs. That reads both ways: a banned form inside a fence is an example, and a trailer inside a fence is an example too — it no longer counts as the disclosure. **The pull-request body only:** the justification is that a forge *renders* a fence as a code block, and a commit message is never rendered — `git log` shows it verbatim — so the commit check keeps the unstripped text and the mid-sentence convention. **What this defends is footer-last.** Bodies picked up a tool's default footer across 78 pull requests — an accident at scale, not an adversary — and a tool appends its footer last, which is caught whatever precedes it. A body *constructed around* the footer is not defended, and never was: a plainly fenced footer passes by design. Within a document-level context the matcher pairs fences the way CommonMark does — same marker character, at least as long, nothing after it, and a backtick opener carrying a backtick in its info string is an inline code span rather than a fence — because a looser test let a footer be stripped while the forge rendered it as an ordinary paragraph. An unterminated block strips nothing, which both fails closed and lets a longer fence quote a shorter one, the shape needed to document this rule at all. **A document containing an HTML block strips nothing**, since the matcher cannot model one and striking less can only over-reject. A fence indented four spaces or led by a tab is not a fence; one inside a first-level list item is *under* the indent limit and is stripped although the forge renders it visibly — an **accepted** limit rather than an outstanding defect, since it needs a body constructed around the footer, which this gate has never defended against (iss-270 records the decision). Bad invocations exit 2 again, as documented. (iss-262 follow-up, iss-268)
- **The attribution gate's fence matcher is now pinned clause by clause.** Four clauses were correct but untested, so a plausible refactor could have removed any of them with the corpus still green — and one had a bypass direction: substituting the marker-character check for a bare emptiness test keeps the matcher terminating while making `---`, `***` and `___` runs into fence delimiters, so a thematic break or a setext heading would start stripping. Seven cases close those, each verified by mutation to fail when its clause is removed, plus the boundary case nothing was covering (a checkable line immediately after a closer) and the known list-item residual for ordered items as well as bulleted ones. (iss-271)
- **`abcd guard` no longer waves through a hazard wrapped in `zsh -c` or `ksh -c`.** The guard descends into an interpreter's `-c` string so a hazard carried as an argument is still matched — but the interpreter set was written out at three separate sites and named only `sh`, `bash`, `dash` and `eval`. A command wrapped in `zsh -c '…'` was treated as an ordinary unknown command, its payload stayed one opaque token, and **every bundled blocker was silently allowed** — including the critical `gh repo delete` and `git push --force`. zsh is the default login shell on macOS, one of the two systems this project's CI runs on, so the wrapper is ordinary rather than exotic. The set is now one shared predicate covering `sh`, `bash`, `dash`, `zsh`, `ksh`, `mksh` and `ash`, with **nowhere left to widen but that one place** — re-listing is how a fix reaches some sites and leaves the rest latent. That is the *interpreter* set only: a command that merely execs another (`nice`, `setsid`, `busybox sh`, `su -c`) is handled by the separate wrapper set, which has gaps of the same shape and is not touched here (iss-272). `eval` keeps its own branch (a builtin, with its own end-of-options rule), and a different *language* stays out: `python -c` and `perl -e` carry source this tokenizer cannot read, so guessing a verdict on them would be unsafe. Their recorded posture is a loud warn — a design target, not yet implemented, so today they remain a silent allow (corrected in Unreleased, iss-315). (gh-297)

- **The rest of the hook plane fails open too.** A skewed plugin install no longer blocks a session through any usage error, not just an unknown sub-verb. On a host hook exit 2 is the host's instruction to *block*, and the previous fix covered only the two parents — a stray positional on a leaf (`abcd guard hook zzz`) and **any unknown flag** still exited 2, so `abcd guard hook --strict` against a binary predating that flag would have blocked every shell command in the session. That is the reachable one: `hooks/hooks.json` ships with the plugin clone while the binary comes from the latest release, so the manifest runs ahead, and adding a flag to an invocation is an ordinary change. Every command a hook can reach now refuses at exit 1 — loud, non-blocking, naming the skew and its remedy. **`guard check` is deliberately excluded** and keeps its exit 2: it is the human and scriptable verb, where a fault must never read as clearance. The guarded set is derived from the manifest in the test, so it cannot drift from what a hook actually invokes. (iss-269)

- **A skewed plugin install no longer blocks the session it is meant to guard.** On a host hook an exit status is an instruction, not a diagnostic: the host reads 2 as *block this action*. Since every command parent began refusing an unknown sub-verb at cobra's usage status, a renamed hook sub-verb made `abcd guard <old-name>` exit 2 — so the guard claimed a hazard verdict it never reached and blocked **every shell command** in the session, and `abcd hook <old-name>` blocked **every prompt**. The manifest and the binary can genuinely skew, because `hooks/hooks.json` ships with the plugin clone while the binary is fetched from the latest release, and the PreToolUse wrapper could not rescue it: it treats 2 as a recognised code, so its *FAILED TO RUN … UNGUARDED* net never fired. The unknown-sub-verb path under the two parents a hook reaches now refuses at exit 1 — loud, non-blocking, naming the skew and its remedy. A mistyped sub-verb still never reads as success; only the code moves. **Scoped, not universal:** a stray positional on a leaf, an unknown flag, and an unknown top-level token still exit 2, none of them reachable from today's manifest (iss-269 carries that gap). One consequence worth knowing: `abcd guard <typo>` now exits 1, which is also `guard check`'s code for a block verdict, so a script keying on the exit code alone can no longer tell a typo from a hazard — the stderr text distinguishes them. The tree-wide usage-error mapping no longer overwrites an exit code a validator chose deliberately, which is what had been silently undoing this. A new test resolves every invocation in `hooks/hooks.json` against the live command tree, enforcing the doctrine that actually survives the skew: the manifest's spellings are **frozen**, and a rename is absorbed by an alias in the binary — because the clone runs ahead of the binary, an alias only ever helps the new side, so editing the manifest to a new spelling is the move that strands older binaries. (iss-267)
- **The attribution gate now catches the footer it was written to catch.** Its banned-footer rule anchored on optional leading whitespace, but the footer a hosted agent platform actually appends is wrapped in markdown emphasis — a leading underscore — so the precise shape that motivated the gate went straight through the pull-request-body check. It was found live on two pull requests whose failing leg happened to be something else, which is how it stayed hidden. The rule now admits an optional emphasis run — italic, bold or bold-italic — with the robot-emoji form allowed on either side of it, since a footer may put the emoji inside the italics or before them. The marker must be attached to the word, exactly as markdown reads it (`*text*` is emphasis, `* text` is a list item), so a bullet describing the banned footer stays documentation rather than a violation — the same writable-about property the line anchor already protects. Eight new corpus cases pin the refused forms and two pin the list-item forms that must keep passing; narrowing the run, dropping either emoji position, or allowing a space after the marker each fails the corpus, so every clause earns its place. (iss-262)
- **A mistyped sub-verb no longer reads as success.** A cobra parent with no `RunE` is not runnable, so cobra printed help and exited **0** without ever running the command's argument validator: `abcd docs nonsense`, `abcd guard nonsense`, `abcd embark nonsense`, `abcd ideate nonsense`, `abcd docs cite nonsense` and `abcd hook nonsense` all reported success to a calling script. Every parent in the tree is now runnable, so its declared argument validator actually runs and refuses an unknown sub-verb at exit 2, while bare invocation still prints help at exit 0. Refusing needs both halves — a runnable parent that declares no validator falls through to cobra's arbitrary-args default and exits 0 anyway — so the guarding test asserts runnability *and* a declared validator across the live command tree, and derives the parents it exercises from that tree rather than a hand-kept list, so a parent added later cannot reintroduce the hole by missing either half. `capture` and `intent` are unchanged — their positional is free text by design, and they keep their own suspected-typo guard. (iss-266; the sweep spc-30 owed after fixing the `disembark` parent alone)

## [0.5.1] - 2026-08-16

### Added

- **abcd is citable, and its sources are on the record.** A root `CITATION.cff` (CFF 1.2.0) powers the forge's cite-this-repository box; the References & sources section of `ACKNOWLEDGEMENTS.md` records the academic literature the design record draws on as a curated, alphabetically ordered list of primary sources; and the canonical CSL-JSON metadata lives at `.abcd/development/research/references.csl.json`, with a documented on-demand `.bib` export for LaTeX toolchains — generated, never committed. (iss-257)

### Fixed

- **A missing plugin binary no longer degrades the whole session in silence.** Session start was the only hook that ever provisioned the binary, so when that one hook did not fire the session stayed broken for good, with every later hook failing as a raw `No such file or directory`. Every binary-invoking hook — the prompt router, the shell guard, the compaction reset, the session-end capture — now guards on the plugin root, attempts a rate-limited silent bootstrap salvage when the binary is absent (one attempt per ten-minute window), resolves the binary plugin-root first and then from `PATH`, and on continued absence prints one plain line naming exactly what is degraded and the install remedy. Session start keeps its loud primary-provisioner role unchanged. (iss-254)
- **`ahoy install` no longer hides a repo's committed record tiers from git.** The public visibility block used to ignore `/.abcd/` wholesale, so on any repo that commits the durable tiers — this one included — new intents and issues vanished from `git status` and `git add` refused them. When `.abcd/` holds tracked files, the block's `.abcd/` entry — and only that entry — now narrows to the local-ephemeral tier, and the install receipt says out loud that the committed record tiers remain published. Narrowing needs positive evidence: a directory whose git cannot be asked, or no repo at all, keeps the declared set, and the `memory/` snapshot fence is unchanged. (iss-255)

## [0.5.0] - 2026-08-16

### Breaking

- **The documented install location is `~/.local/bin`, and nothing abcd runs asks
  for administrator rights** (iss-171). The README one-liner drops `sudo` and
  copies the verified binary into `~/.local/bin`; `abcd ahoy install` writes its
  `PATH` entry there too, creating the directory when absent. **What existing
  users see depends on how their binary got there.** An abcd-owned symlink — the
  thing `ahoy install` writes — is found anywhere on `PATH` and adopted in place,
  so nothing changes. A binary the old one-liner *copied* into `/usr/local/bin`
  is a plain file abcd does not own: it is never adopted, and a new entry in
  `~/.local/bin` lands behind it on `PATH`, so the copy is still what runs. That
  case now reports a `symlink.shadowed` gap naming the copy, both from `ahoy`
  and on the install run itself; the remedy is to delete the stale copy
  (`rm /usr/local/bin/abcd`, which needs the rights that put it there) or to
  install ahead of it with `--bin-dir`. abcd will not remove it — it never
  touches a binary it does not own. A system-wide directory is reachable only
  through an explicit `--bin-dir`, which fails loudly when it is not writable
  rather than re-running itself with privilege: abcd escalates nothing, so there
  is no fallback to hide the refusal behind. Two more gaps arrive with it:
  `~/.local/bin` not on `PATH` is its own named gap carrying the one-line
  `export PATH="$HOME/.local/bin:$PATH"` fix (abcd prints it and never edits a
  shell profile), and an abcd-owned `PATH` entry whose binary has gone is
  reported as dangling rather than silently trusted. Install refuses to create a
  link whose target does not exist, because a dangling `abcd` early on `PATH`
  shadows every working one behind it, and it reports every such refusal on the
  result rather than leaving a gap to speak for it. The old detector recognised
  exactly one blessed target, so a working `~/.local/bin/abcd` reported
  `symlink.missing` while the detector was itself running as that very binary,
  and "fixing" it would have written the shadowing link.

### Added

- **A stale abcd never answers silently** (itd-111). Every surface now knows its
  own vintage and says so. `abcd version` and `abcd ahoy` print the install mode,
  the running binary's vintage (its build revision in a source checkout, its
  pinned version otherwise), and whether it is up to date, stale, or of an
  undeterminable vintage relative to the on-disk reference. At session start, a
  binary behind (or a dirty rebuild atop) its own source tip is named with the
  one-command rebuild fix. `abcd ahoy install` refuses before any write when the
  binary is stale against its tip or its vintage cannot be determined — the trap
  where month-stale install logic silently ran against a machine — with
  `--allow-stale-binary` as the documented override. And `abcd version --check`
  is the one command that reaches the network: it fetches the latest release
  once, compares, and reports with its source named. Every other path reads only
  what is on disk.
- **`/abcd:intent` decomposes a proposal before filing it** (itd-84, MVP
  rung). The surface page now carries a hand-run protocol that routes each
  part of a proposal to its record home (capability → intent, trust rule →
  ADR plus brief invariant, stance → principle, plumbing → brief), surfaces
  typed links to existing records, and renders an advisory FILE-AS-IS /
  SPLIT / HOLD verdict a human confirms; the planning interview runs the same
  step. Not yet automated: the deterministic pre-pass and the capture-time
  validator are future rungs, and every hand-run is graded into a calibration
  corpus that gates them.
- **The attribution gate reads the git identity, not only the message.** A commit
  authored and committed as `Claude <noreply@anthropic.com>` carried a fully
  compliant message — `Assisted-by:` trailer, no banned footer — and sailed
  through the gate, because the gate read only messages and bodies. The
  contributor graph is built from commit authorship plus `Co-authored-by:`
  trailers, so that one identity put an AI at #2 in the graph twice over: once
  for the commit itself, and again on every squash merge, where the forge
  auto-appends a `Co-authored-by:` for any branch author who is not the PR
  author. The commits half now refuses an AI author or committer identity —
  whole-name match on the assistant names AI tools stamp by default, plus the
  vendors' address space, vendor-agnostic in intent like the co-authorship ban —
  while the bot exemption is untouched and a human whose name merely contains an
  assistant's name still passes. The corpus at
  `scripts/check-attribution-cases.sh` grows a commits-mode section that proves
  all of it against a scratch repository.

- **The attribution gate accepts the trailer forms actually in use, and refuses AI
  co-authorship whoever wrote it** (iss-214, iss-215). Two defects in the gate's first cut. Its trailer
  pattern had no bracket in its character class, so `Assisted-by:
  Claude:claude-opus-5[1m]` — an exact model identifier, carried by 38 commits of
  this repository's own history — was rejected while the unbracketed form passed,
  so an agent disclosing its precise model followed the prose and failed the check.
  And the co-authorship ban named one vendor, so `Co-authored-by: ChatGPT` passed
  while `Co-authored-by: Claude` did not, leaving the gate effective only for as
  long as the assisting model was Claude. The trailer now admits an optional
  bracketed context suffix; the co-authorship ban matches the trailer KEY rather
  than a vendor name; and the "generated with" ban matches the footer's shape, so
  `Generated by [tool]` is caught alongside `Generated with [tool]`. A test corpus
  at `scripts/check-attribution-cases.sh` pins all of it — including the historical
  identifiers and the shell-metacharacter body — and runs in the gate's own
  workflow, so the rules are proven rather than asserted. A bare vendor with no
  version stays refused, and refusing every co-authorship trailer refuses a human
  one too: abcd defers DCO until the repo is public or takes an outside
  contribution, so there is no such case today.

- **The AI-attribution convention is enforced, not merely written down.** A new
  `attribution` workflow fails a pull request whose commit messages or body break
  the rule `AGENTS.md` and `CONTRIBUTING.md` state: the kernel trailer
  `Assisted-by: Claude:<model-version>`, never `Co-Authored-By:` for an AI, and
  never a tool's own "Generated with <tool>" footer. `scripts/check-attribution.sh`
  holds the logic and runs locally as `make check-attribution` for the commit half.
  The convention had been prose since the beginning and drifted anyway — a
  reconciliation sweep across 78 pull requests was needed once before, after PR
  bodies picked up a tool's default footer. The body half is the half that slips,
  because it comes
  from a tool default rather than from a contributor's habit, so the trigger
  includes `edited`: a body corrected or broken after opening is re-checked. Bot
  authors are exempt — announced in the log rather than silent, and applied inside
  the steps so the job always runs and the check always reports, which is what makes
  the workflow safe to mark required: a required check that never reports leaves a
  pull request waiting on it forever. The gate binds only once it is added to the
  branch's required status checks.

- **A dependency bump that lands on a release workflow can be carried into the
  template it was rendered from** (iss-209). `.github/workflows/release.yml` and
  `auto-release.yml` are rendered from
  `internal/core/launch/scaffold/templates/*.tmpl`, and `TestSelfScaffoldParity`
  holds the two byte-identical so that abcd's own release exercises the machinery
  a managed repo receives. Dependabot sees only the rendered side — its
  github-actions ecosystem discovers `.github/workflows/*` and composite action
  manifests, and no ecosystem scans a `.tmpl` under `internal/` — so every action
  bump it opens broke that parity with no mechanical way back. `make
  scaffold-sync` now propagates the pinned refs from the committed workflows into
  the templates, and `make scaffold-sync-check` reports the same drift without
  writing. Only the ref moves: indentation, list markers and version comments
  survive byte-for-byte, an action the workflow does not pin is left alone, and an
  action pinned to two different refs in one workflow is refused rather than
  guessed. The propagation is one-way by design — re-rendering the template over
  the workflow would revert the bump. `TestSyncRepoPinsIsCleanToday` fails
  preflight when a workflow pin has moved without the template following, and
  names the command that fixes it.

### Fixed

- **The guard now reads the execute-a-string wrapper family, and a warn is no
  longer silent on the hook** (iss-200, iss-231). A command carried as a data
  argument — `sh -c '<payload>'`, `bash -lc "<payload>"`, `eval '<payload>'`, and
  GNU `env -S<value>`/`--split-string` — used to sail past every blocker: the
  payload was one opaque token the matchers never looked inside, so `env -S 'gh
  repo delete owner/repo'` and `sh -c 'git push --force'` were accepted. The guard
  now expands each payload once and matches it as if it had been typed inline, so a
  hazard inside blocks (or, for a warn-tier hazard, warns) exactly as the bare
  command would. The `sh`/`bash`/`dash` `-c` command string is read as the shell's
  first non-option operand, so an option wedged after `-c` (`sh -c -x '<payload>'`,
  `bash -c -- '<payload>'`) can no longer hide it, and `eval` drops a leading `--`
  before joining; when options make the operand impossible to locate the guard warns
  rather than allowing. `env -S` is read on the raw tokens in every spelling — separate,
  glued, `--split-string=`, its abbreviations, and bundled short clusters — at
  every `env` in a wrapper chain, and its value is split only when it decodes to a
  provably plain command; anything else (an expansion, a quote, a leading option, an
  escape env itself would reject) is refused rather than guessed. A payload the
  guard cannot read splits by posture: an uninspectable `sh -c`/`bash -c`
  (a `$(...)` substitution, a pipe into an interpreter) is a loud warning, while an
  uninspectable `env -S` or a nest deeper than two layers is blocked outright. And a
  warn on the pre-tool-use hook now exits non-zero-but-non-blocking so its message
  is actually seen — a hook that exits zero has its stderr discarded, so every warn
  (for example `git reset --hard`) had been running as if allowed with nobody told.
- **The one instruction that resolves the no-binary-on-`PATH` state can now be run
  in that state** (iss-207). The bootstrap's success notice and the README both
  said to run `abcd ahoy install` once — a command whose whole premise is that
  `abcd` is not a name the shell can resolve, so it failed with "command not
  found" for precisely the reader it was written for. On the first manual install
  the consequence was not cosmetic: the agent reading the notice could not run the
  printed command, invented a `go run` incantation reaching into the harness's
  plugin cache, and told the user to run that instead — a source-build path
  needing a Go toolchain, and not the documented install at all. The notice now
  prints the absolute plugin-root path the script already holds, shell-quoted so
  a plugin root containing a space, an apostrophe, a `$` or a backtick still
  pastes as one word, and with the invocation last on the line so it stays
  copy-pasteable to the end. The README carries the same form with the one part a
  committed file cannot know left as a placeholder, says what that placeholder is
  in host-agnostic terms, and points a reader who cannot instantiate it at the
  install one-liner, which needs no plugin root. CI holds both surfaces — every
  `ahoy install` either one prints must be reached through a path, not a bare
  name, and the printed command is handed to a real shell against a hostile path
  to prove it runs as pasted — while the end-to-end reading of it on a real
  plugin cache remains the manual install gate.

- **The session-start hooks run after the bootstrap that provisions their binary,
  and a successful install reads as success** (iss-204, iss-208). The hook
  manifest listed the bootstrap and the two binary-backed commands as three
  sibling `SessionStart` entries and relied on list order; the harness runs every
  hook matching an event in parallel, so both gated entries raced a ~10.7 MB
  download, lost, printed "the plugin binary is not installed", and genuinely did
  not run — on every fresh install and every plugin update, since an update lands
  in a fresh cache directory with no binary. The three entries are now ONE
  command that runs the bootstrap and then both binary calls in a single shell,
  so the sequencing is owned by the manifest rather than assumed of the harness.
  Chaining them makes two further properties load-bearing, and both are held
  explicitly: the hook payload is read once and piped to each call separately,
  because every hook verb consumes the whole of stdin and a shared stdin would
  leave `session-start` reading EOF and silently disabling its notices; and
  `session-start` runs ahead of `prompt-router-reset`, whose unconditional
  success diagnostic would otherwise be the one line the transcript renders.
  The bootstrap's own message is emitted first, which is what the transcript
  renders: on a fresh install the visible line is the checksum-verified success
  rather than one of two missing-binary complaints, and the two complaints
  collapse into one. The honest-failure posture is unchanged — a refusal keeps
  its message and its exit code, a binary that is genuinely absent is still said
  out loud, and the binary calls' stdout still reaches the model untouched. The
  spec that shipped the bootstrap carried the false warrant ("ordering within one
  event's hook list is preserved by the harness") as a load-bearing claim; it is
  corrected in place, with the brief's two descriptions of the manifest. Parallel
  hook execution and the plugin cache are not present in CI, so the end-to-end
  proof is the manual install gate; what CI holds is the manifest's shape and the
  chained command's behaviour against fixtures.
- **`ahoy install` prompts read a piped answer, in a fixed order, and `--yes` says
  what it does not cover** (iss-167, iss-166). The prompter attached to stdin only
  when stdin was a terminal, so `yes | abcd ahoy install` — the first thing an
  agent reaches for — arrived as a decline on every question, and the interactive
  path could not be driven at all: the agent reported failure and handed the step
  back to the human. Prompts now read stdin whether or not it is a terminal, and
  off a terminal each question's answer is echoed to stderr, so a piped run leaves
  a transcript of what was asked and answered. Piped answers are positional, so
  the approval questions are now asked in a **fixed order** — dependency,
  safe-autocreate, config-change, user-state, plugin-owned, the order the apply
  pass acts in — where the walk previously ranged over a map and handed out a
  fresh permutation on every run: the same command approved a different category
  each time, exiting 0 and reading as a clean install. One line answers one
  question, which is why `yes` is the documented form. The safe default is
  unchanged:
  answers that run out read as EOF, and EOF declines every confirm and takes the
  default for every prompt, so an unattended run still adopts nothing it was not
  told to adopt. The interactive path at a terminal is untouched. Folded in:
  `--yes` deliberately does not adopt the optional git-identity pin — the pin
  records whatever identity is currently configured, and a blanket approval would
  canonicalise a sandbox or agent identity, the very value the identity gate
  exists to reject — but it reported "already up to date" without mentioning the
  skip. The exclusion is now stated in the flag's own help, carried in the install
  envelope as `optional_skipped`, and printed with the way to apply it —
  `yes | abcd ahoy install` — which the piped answer makes available to a
  non-interactive caller for the first time. A run that must neither block nor
  prompt closes stdin and pre-answers
  (`abcd ahoy install --yes --refuse-adopt < /dev/null`); the plugin surface says
  so, because reading a non-terminal stdin means a stdin held open and silent
  makes a prompt wait rather than decline.
- **An `ahoy install` receipt is safe to paste** (iss-177). Every apply step
  reported its write as an absolute path and the CLI printed them verbatim, so a
  receipt pasted into an issue or a transcript carried the developer's home
  directory and username — while the sibling verbs already routed their error
  text through a shared path scrub the receipt did not use. The receipt now
  reports a repo write repo-relative (`.abcd/config.json`) and a user-scope write
  home-relative (`~/.abcd/history/index.json`), leaving a location that names no
  developer (`/usr/local/bin/abcd`) exactly as written — the same limit the error
  scrub already states, through the same primitive, which moved to
  `internal/fsutil` so the two cannot drift. The scrub sits at the one seam every
  step reports through rather than in each step's string, and a test holds that
  seam to being the only writer of the receipt, so a step added later cannot
  reintroduce an absolute path by forgetting.
- **The command surface reaches the binary a plugin install actually provisions**
  (iss-205). Every command file resolved the binary as a bare `abcd` on `PATH`
  with a `go run ./cmd/abcd` fallback, and none named `${CLAUDE_PLUGIN_ROOT}` —
  while the bootstrap hook installs its checksum-verified binary *into the plugin
  root* and leaves nothing on `PATH`. The two halves never met: a fresh install
  worked only because the marketplace clone happened to carry `cmd/`, costing 54
  seconds and a Go toolchain, and on a machine without Go the whole `/abcd:*`
  surface was non-functional despite a healthy binary sitting in the plugin root.
  The resolution ladder in all 17 binary-invoking command files now runs
  `"${CLAUDE_PLUGIN_ROOT}/abcd"` first, `abcd` on `PATH` second, and `go run
  ./cmd/abcd` third and explicitly only in a source checkout — the published
  payload carries no `cmd/`, so an unqualified third rung prints an instruction a
  plugin user cannot follow. Every fenced command line, which is what an agent
  runs verbatim, carries the plugin-root form.
  `TestCommandSurfaceResolvesBinaryFromPluginRoot` keeps it that way: it fails if
  any file under `commands/` names the binary without the plugin-root rung first,
  hands over a fenced invocation that resolves any other way, leaves a `go run`
  rung unqualified, or drops the ladder paragraph. It runs under `go test ./...`,
  so `make preflight` and CI already execute it rather than needing a target
  anyone can forget to wire.

- **The build plumbing's own comments describe the gate suite that runs**
  (iss-182). The `Makefile` preflight comment claimed the target ran "the same
  steps CI's check job runs" and named only the reviews-charter gate, though the
  recipe takes three lint prerequisites (`lint-reviews`, `record-lint`,
  `docs-lint`) and CI additionally runs a `gofmt -l .` format gate that preflight
  does not; the `.githooks/pre-push` comment called what the hook enforces a
  "check-job trio", undercounting those lint gates, and listed only the
  secret-scan and workflow-audit lanes as Actions-only; and the `ci.yml` header
  omitted the check job's gofmt, record-lint and docs-lint steps along with the
  reviews-charter and smoke jobs. All three now state what actually runs.
  Comment-only — no recipe, hook logic, workflow step, or gate behaviour moves.

- **The record describes the `.abcd/**` exclusion by the channel it is true of**
  (iss-183). The blanket present-tense claim — `.abcd/**` "never ships", or is
  "excluded from the release artifact by packaging" — survived across
  `CONTEXT.md`, `AGENTS.md`, both `.abcd/` READMEs, four brief sections, the
  release glossary term, the Phase 1 expectation and a scanner code comment,
  after the README alone was corrected. The exclusion is implemented but has
  never run on a release: the launch bundler denies the `.abcd` namespace
  structurally, while a marketplace install takes the repository root and GitHub
  attaches an auto-generated source archive to every release, so only the
  released binaries omit the directory. Each descriptive instance now says so —
  present in every repository checkout, marketplace installs and release source
  archives included, never in the released binaries — and names the bundler as
  the implemented mechanism it is. Decision records, dated plans and intent
  bodies keep their original wording.

- **Merging a rule-set overlay onto a base that declares no domains no longer
  panics** (iss-187). `rules.Merge` promises that new domain keys are added, but
  it wrote them into a map it never allocated when the base carried no domains of
  its own — a valid rule set that the validator accepts — so the merge crashed
  instead of returning the overlay's domains. It now allocates that map before
  adding the overlay's keys, matching the guard registry's loader. No behaviour
  changes for the rules a repo loads today, where the base is always the bundled
  default set.

- **`abcd capture resolve`/`wontfix` no longer strand an issue across two status
  directories on a failed move** (iss-186). The transition wrote the destination
  file, then removed the source; if the removal failed for a reason other than
  "already gone" (a read-only remount or a restrictive attribute on the source
  directory), the error surfaced after the destination already existed, leaving
  the same issue id present in both `open/` and its target directory. From then
  on every later transition on that id was refused as a duplicate, with no
  repair verb — the file had to be deleted by hand. The move now rolls the
  destination back when the source can't be removed, so a failed transition
  leaves the ledger exactly as it was before the attempt and a retry is all
  that's needed.

## [0.4.2] - 2026-08-06

### Added

- **`context_citation_currency` — the orientation doc cannot ground a live
  caveat in a record that is finished** (iss-42). `CONTEXT.md` is the first file
  a session reads and its sharp-edges list is the paragraph a reader trusts
  before they have read anything else, yet nothing required that list to be
  revisited when the record it cites moved — so the staleness was structural, not
  incidental, and recurred every time a cited record shipped, resolved, closed,
  or was superseded. The rule resolves every `iss-N`, `itd-N`, `spc-N`, and
  `adr-N` handle the sharp-edges section names against the store that holds it,
  and blocks any citation whose target sits in a terminal lifecycle state —
  `resolved`/`wontfix` for an issue, `shipped`/`superseded` for an intent,
  `closed` for a spec, and a declared supersession or a retired status for an
  ADR, whose flat store carries its lifecycle in frontmatter rather than in a
  directory. Scope is one section of one document on purpose: a shipped intent's
  evidence trail, a supersession chain, and a dated plan all name closed records
  legitimately, and only the living orientation doc claims to describe what is
  true right now. A handle that resolves to no record is left alone — dangling
  cross-references are `record_schema`'s question, already answered there. It
  fails closed on the three ways an armed gate could check nothing: no target to
  read, no sharp-edges section in it, and configured stores that resolve no
  records at all, which reads exactly like a clean section. Any abcd-managed repo
  enables it by declaring its own `target` and `record_stores` in
  `.abcd/record-lint.json`, and may name a different section with `section`.
- **The development record map's `research/` row is derived rather than
  hand-kept.** An `index_drift` region holds the row to the directory's actual
  subdirectories, so a routing claim naming a child that does not exist — or
  omitting one that does — fails the record gate instead of quietly misdirecting
  a reader.
- **`delivery_state` — the changelog cannot credit an intent the record calls
  unbuilt** (iss-41). An intent in `drafts/` is a captured idea nobody has
  committed to build, so the intent tree and a delivery entry citing it say
  opposite things about the same work — and the tree is the side nobody re-reads.
  The rule reads each version entry's delivery sections — `Added` and `Changed`,
  plus any heading a repo names in `delivery_sections`, which is unioned with
  those rather than substituted for them so a config can widen the gate but never
  narrow it — and blocks any `itd-N` citation whose intent still sits in
  `drafts/`. Non-delivery sections are out of scope on purpose: an id
  under `Fixed` is normally provenance for a defect — which draft two branches
  minted at once — not a claim that the intent is built. Its two remedies are the
  two truths a finding can be reporting: the intent shipped whole and was never
  promoted out of `drafts/`, or the entry credits an intent for less than it
  promises, in which case it describes the capability without the citation, since
  an intent is delivered whole or not at all. It fails closed on the three ways an
  armed gate could check nothing — no changelog to read, no intents store to
  resolve against, and a store holding none of the lifecycle buckets, which is
  what a root pointed one level too deep looks like and reads exactly like a clean
  corpus. Any abcd-managed repo enables it by declaring its own `changelog` and
  `intents_root` in `.abcd/record-lint.json`.
- **`index_drift` gains `dir_entry`, so a listing can enumerate records by id.**
  The rule compared a document's entries against whole filenames, which only ever
  agreed when the document transcribed slugs — a listing nobody writes by hand.
  `dir_entry` is the mirror of `entry` on the directory side: a regexp that
  reduces each file's stem to the part the document enumerates — a record's id
  rather than its id-plus-slug filename — and drops any stem it does not
  describe. That is what lets the brief's later-phase list be gated by the same
  one rule instead of a second one shaped like it. It is rejected in `absent`
  mode, which resolves listed paths rather than reading a directory.
- **`record_schema` — the design record is checked across its stores, not just
  inside each one** (iss-39). Every existing record rule asks a question about one
  store: is this intent's bucket schema right, does this spec agree with its
  intent. None of them asked the questions that only make sense between stores,
  which is where a record actually drifts. The new rule reads the ADR, intent,
  spec, and issue stores in one pass and holds four invariants: a cross-reference
  field (`supersedes`, `related_adrs`, `related_intents`, `builds_on`,
  `blocked_by`) names a record the corpus has — or one a successor declares it
  superseded, since a pruned record is accounted for rather than lost; a
  supersession is declared from BOTH sides, so a record can no longer contradict
  itself about which decision is in force; a filename and the id inside it agree,
  so one record cannot answer to two handles; and every directory that should
  hold records is enumerated — an undeclared bucket in a store root, and a
  subdirectory inside a bucket or a flat store — so a directory nobody declared is
  a finding rather than a place records hide from every check. A supersession may
  cross stores — an ADR that redecides the question an
  intent rested on retires that intent — so `superseded_by` accepts `adr-N` as
  well as `itd-N`. That widening makes `intent_lifecycle`'s own target check
  looser on its own: it reads only the intent tree, so a repo arming it WITHOUT
  `record_schema` accepts an `adr-N` successor without resolving it. The two are
  meant to be armed together, and `record_schema` is what resolves a cross-store
  target. Cross-references are checked in frontmatter rather than in prose on
  purpose: a frontmatter handle is a machine-readable claim that the record
  exists, while prose legitimately names ids that do not resolve. A retirement
  declaration is bounded by what the store has issued, so `supersedes:` cannot
  mint a phantom id that then resolves everywhere else. Any abcd-managed repo
  enables it by declaring its own `record_stores` in `.abcd/record-lint.json`.
- **`index_drift` — a hand-written directory index is gated, not trusted**
  (iss-38). A README that enumerates its sibling files by hand is a second copy
  of something the filesystem already knows, and it drifts the moment a file is
  added, renamed, or shipped — silently, because nothing was checking. The rule
  reads a region a document fences with `<!-- index: <id> -->` and holds it to
  the directory it enumerates: in `exact` mode the listing and the directory must
  agree in both directions, so a file added without a line and a line kept for a
  file that has gone are each a finding; in `absent` mode every listed path must
  still be missing from the tree, which is the shape a "planned seams" list has,
  where the drift is a seam that shipped while the list still calls it planned.
  Scoping is by explicit marker plus a configured entry pattern rather than by
  parsing arbitrary markdown, so unrelated prose around a list cannot produce a
  finding and no bespoke parser is needed per README. It fails closed on the
  three ways a gate could be quietly disarmed — a region deleted while its config
  entry remains, a region that parses to no entries at all, and a malformed index
  spec (no document, no directory, no entry pattern, an uncompilable pattern, an
  unknown mode) — the last as a loud configuration error rather than a pass. Any
  abcd-managed repo enables it the same way: an `index_drift` block naming its
  own document/directory pairs in `.abcd/docs-lint.json`.
- **`abcd banlist` — the names a repo must not publish, in two layers** (itd-74,
  spc-20). Enforcement splits by sensitivity, because a deterministic CI gate is
  the right tool for a public banned name and the wrong place for a private one:
  the rule would have to contain the very string it forbids. The **public** layer
  is the `banned_tokens` family of `.abcd/docs-lint.json` — the same primitive
  that already gates this repo's harness names, not a second mechanism — with
  verb-written entries under a `names/` id prefix that marks what the verb owns:
  `list` renders the whole family, and a removal is refused for a hand-curated
  entry. Config edits are byte surgery on the located array rather than a
  re-marshal, so an add is one inserted line, a remove is one deleted line, and
  add-then-remove returns the file to its exact bytes. The **private** layer is a
  gitignored per-machine store read by the committed pre-commit guard, and its
  visibility follows: entries render by key only, never their pattern, and the
  redaction is structural — the entry type carries no pattern field, so no
  rendering can leak one. A private pattern is entered by piping it on stdin
  (`printf %s 'PATTERN' | abcd banlist add --private KEY -`), which is the
  recommended form because an argument is world-readable in `/proc/<pid>/cmdline`,
  is captured by process auditing, and lands in shell history. Each layer is
  validated against the engine that enforces IT — a private pattern by the guard's
  own grep, a public one through the linter's compile path — so an entry cannot be
  stored as healthy while it matches nothing; and `add --private` refuses outright
  if git does not ignore the store's path, since the layer rests on that file being
  untracked. `add` and `remove` name their layer explicitly (neither flag and both
  flags exit 2); bare invocation and `list` are read-only, both state their reach
  plainly, including that CI cannot enforce the private layer, and `list --private`
  separates a line the guard cannot use from one it accepts but reads differently,
  because the first stops every commit and the second stops nothing.
- **`abcd ahoy` scaffolds the whole two-layer name banlist** (itd-74, spc-20). A
  repo becomes name-safe by being abcd-managed rather than by a maintainer
  hand-wiring the files. Install writes FIVE artefacts, each reported by name on
  the status board: `.githooks/pre-commit` (the guard), `.githooks/pre-merge-commit`
  (git runs no pre-commit for a merge commit, so a banned name would otherwise walk
  into history the moment a merge commit carrying it is made), an appended
  `.gitattributes` line keeping both hooks at LF (a `core.autocrlf` checkout
  rewrites a script git executes, and its shebang stops resolving),
  `.abcd/docs-lint.json` carrying an empty public banned-names family, and the
  documented private stub in the gitignored local tier. A clone arms the hooks once
  with `git config core.hooksPath .githooks`; abcd never sets it, and no surface
  reports a committed hook as a running one. The merge half is written ONLY beside
  abcd's own guard, identified by a whole `# abcd-name-guard: v1` line: beside a
  maintainer's own hook it would both claim coverage it has not got and silently
  start running that hook on merge commits, which git never did. The public family
  is seeded EMPTY on purpose — abcd cannot know which names a repo may not publish,
  and a ban nobody declared would fail a build over a word the maintainer never
  chose. Every write is create-if-absent and contained: a hook, a CI-gating config,
  and above all a populated private store are the maintainer's, and paths resolve
  through a containment root so a symlink committed at `.githooks` or at the local
  tier cannot land an artefact outside the repo while the surfaces report the
  in-repo path. The stub is written only where `git check-ignore` itself reports the
  store's path as ignored, not where a comparison of `.gitignore` text suggests it:
  a repo can carry a byte-perfect block and still track the store, and a stub git
  would track is the hazard rather than the remedy. Where git cannot be asked at all
  — missing from PATH, a corrupt `.git` — a repo-shaped directory fails closed
  rather than borrowing a plain folder's answer. The public config is held to the
  same rule: abcd does not write one into a path git ignores, because it would have
  to report it unenforceable in the same breath. The stub's worked examples are all
  commented out — a fresh scaffold parses to zero entries, and the guard says so
  loudly at commit time instead of looking like protection — and every illustrative
  value in it is a reserved documentation value (RFC 5737, RFC 3849, RFC 2606, RFC
  7042) or a persona-derived fixture host, judged by the repo's own
  network-identifier detector.
- **The name guard refuses copies of the private store, with a published escape**
  (itd-74, spc-20). The store-path refusal matched only the local tier, so a COPY of
  the private banlist anywhere else — `notes.txt`, a `.bak` beside it, or a `git mv`
  out of the tier — committed every pattern in clear while the guard announced a
  clean check: the entries cannot catch their own text, because they are escaped
  regular expressions and a pattern does not match itself. Three tests now: a staged
  path inside the local tier (including a rename's source path, and not escapable),
  a staged blob whose first line is the format declaration, and a staged path whose
  basename is the store's filename. They are shape tests on a mistake rather than a
  net against someone determined — a copy with the declaration stripped or displaced
  still commits — and they carry a per-file escape, because a repo that legitimately
  commits a store-shaped file (a fixture corpus, a doc quoting the declaration) needs
  one that is not `--no-verify`: a second line reading `# abcd-banlist-example`
  exempts a blob from the copy refusals and from nothing else, its content still
  scanned against every entry. The guard also pins `PATH`, `IFS` and xtrace and
  unsets any inherited shell function shadowing a command it runs, as its first
  statements, and BLOCKS loudly when a tool it needs is missing rather than failing
  as a mute exit 127; a machine with a nonstandard prefix extends the pin with
  `git config --local abcd.guardPath <dir>`, never an environment variable, since a
  repo-scoped environment is the hole the pin exists to close. The format declaration
  must be line 1 or nowhere: a blank line, a comment, a duplicate below it, or any
  prefix bytes before it is a damaged declaration rather than a silent downgrade to
  the legacy format, and both readers say so identically.
- **Every surface that describes the private layer states its reach** (itd-74,
  spc-20). `abcd ahoy` now reports the name guard's state — what occupies each hook
  path, whether the public family can actually be enforced, and what shape the
  private layer is in on this machine — and the status line, the JSON envelope, and
  the `abcd banlist` verb all carry the same sentence: CI cannot enforce the private
  layer; it protects only machines that have opted in, and only the commits git runs
  a hook for, so a fast-forward `git pull`, a rebase, a `git am`, a `git revert` or a
  cherry-pick bypasses it, as does `--no-verify`. The list is explicitly
  non-exhaustive and names nothing that is in fact covered. The reach travels inside
  the reported state rather than being added by a renderer, because a machine
  consumer reading "hook committed" beside a present store would otherwise draw
  exactly the wrong conclusion. Where a claim cannot be supported it is withdrawn
  rather than softened: a docs-lint config git ignores — the state
  `visibility: public` puts every repo in, since the installed fence ignores the
  whole `.abcd/` namespace — is reported as NOT ENFORCEABLE instead of as the
  committed, CI-enforced layer, with the placement question left for a maintainer to
  settle (iss-176). The status pass reads the private store's shape (its format and
  two counts) and never its content: the patterns are the secret, and a status board
  is the surface that must not hold them.
- **The private name guard refuses by key and says when it is inactive** (itd-74,
  spc-20). The committed `.githooks/pre-commit` guard checks the CONTENT of every
  staged file, read out of the index, and on a match refuses the commit naming the
  entry key alone: the matched text and the pattern value never reach stdout,
  stderr, or a log, because a refusal that echoed the string would defeat the layer
  at the moment it worked. The pattern reaches grep on stdin rather than in argv,
  for the same reason. Hostnames, IP and CIDR values, MAC addresses, and device
  names are ordinary entries, matched exactly as a name is, and so are binary
  blobs — a name in one is in history just the same. The store declares its own
  format on its first line: `# abcd-banlist: keyed` means every line is
  `KEY<space-or-tab>PATTERN`, and no declaration means every line is one whole-line
  pattern under a synthetic key, so an older store keeps matching exactly what it
  always matched and no part of any line is ever read — or printed — as a key. A
  line that does not parse, a pattern the engine refuses, and any git step that
  fails are each a refusal naming a step or a line number: an unusable entry is
  never skipped, and a check that could not run must never look like a check that
  passed. A store that is absent, or present with no entries, prints a loud warning
  that the layer is inactive on this machine and lets the commit through: it
  protects machines that opted in, and silence must never impersonate protection.
  It reads each staged blob stage-explicitly (so a file literally named
  `0:README.md` cannot hide behind git rev-magic), scans the staged PATH strings as
  well as content (a banned name in a filename enters history just the same), skips
  a staged gitlink rather than fail-closing on a submodule it cannot read, refuses
  to commit the private store itself, and announces the format and entry count it
  read before the scan so a stripped format declaration cannot silently downgrade it.
- **A citations family in `abcd docs lint`, with zero network in the gate**
  (itd-101, spc-17). Cited references rot silently — pages retitle, URLs
  redirect, whole platforms announce their own shutdown — but a gate that dials
  out to notice is a gate that flakes. So the checking splits in two. The lint
  side, landing here, reads only committed markdown, committed config, and a
  committed baseline: `citation_footnotes` holds a page's footnote markers and
  definitions in bijection (an unreferenced definition counts, being the way a
  reference page quietly stops meaning what it says); `citation_crosswalk_rows`
  requires every crosswalk table row to carry a footnote; `citation_url_syntax`
  checks cited URLs and DOIs are well-formed; and `citation_source_policy`
  refuses aggregator domains named in config — a list that ships empty, because
  naming one is a project's editorial policy and never something the gate
  invents on its behalf. A page's citations are its footnote definitions, not
  its prose, so ordinary body links stay `links_resolve`'s business.
  `citation_baseline` enforces the committed record offline — no cited URL
  without an entry, none recorded broken, none whose recorded final address has
  drifted from what the page cites, and a 180-day staleness warning. Each rule
  is opt-in per repo, and the whole family is inert until configured.
- **`abcd docs cite refresh` — the one verb that fetches, so the gate never has
  to** (itd-101, spc-17). It collects every cited URL through the same collector
  the lint uses, gives each exactly one bounded attempt, and rewrites the
  committed baseline. It never retries — a run's cost cannot become a function of
  how many links are failing, nor a burst against a struggling host — and it never
  reads a response body, because liveness is a property of the status line and a
  citation to a huge file should cost a response header, not a download. Sources
  that refuse automated fetchers (401, 403, 406, 429) are **not** recorded as
  broken: a refusal says the fetcher may not look, which is a different fact from
  the source being gone, so those URLs get no invented entry and are printed as a
  manual checklist naming exactly where each is cited. A current human-verified
  receipt is preserved verbatim and not even re-requested; once it ages past the
  staleness threshold it is re-checked like any other, because human and machine
  verifications share one clock. Receipts for addresses the documentation no
  longer cites are dropped.
- **`abcd docs cite confirm` — recording that a human cleared a queued link.**
  Name the URLs, or pass `--receipt` with a receipt file; both assemble the same
  schema, so the generated checklist page that lands later is a different producer
  of one input rather than a second pathway. Only URLs the documentation actually
  cites can be confirmed, and one bad line refuses the whole receipt rather than
  half-applying it. The receipt records **that** a human verified a citation and
  **when**, never how — the schema declares no such field and decoding rejects
  unknown keys outright.
- **The citation baseline surfaces where maintainers already look.** `abcd ahoy`
  reports its coverage and age on one line in any repo that has armed the rule;
  `abcd launch --dry-run` gains a `citation-baseline` gate that names entries
  approaching the staleness blocker while still letting a release cut, and refuses
  on ones that are overdue, broken, or unreceipted. `abcd docs lint
  --release-gate` promotes an overdue citation from a warning to a blocker — the
  flag is the trust root, so a repository cannot defang its own release by editing
  a committed config, and an ordinary commit is never blocked by the calendar.
  The flag is built and tested but **not yet passed by `release.yml`**, which
  still runs the plain `abcd docs lint`; wiring it into the release workflow is a
  CI change needing its own sign-off, and until it lands the 365-day threshold
  warns at release time rather than blocking.
- **The citation gate is armed for this repository.** 50 of the 51 URLs cited
  under `docs/` carry a receipt, and four citations that had silently drifted
  behind redirects now name the address they actually resolve to — rot nobody
  would have caught by reading. The fifty-first answers HTTP 403 to every
  automated fetcher and is waiting in the manual queue, so `abcd docs lint`
  reports it as unreceipted until a maintainer opens it and runs `abcd docs cite
  confirm`. That report is the mechanism working: no receipt is ever written on
  a human's behalf.
- **A schema-versioned citation baseline at `.abcd/citations-baseline.json`.**
  Per cited URL it records the final resolved address, when it was last checked,
  the outcome, and whether verification was automatic or manual with its date.
  It records nothing about *how* a human verified, and cannot be made to: the
  schema declares no such field, and loading rejects unknown keys outright, so a
  hand-added `method` or transcript is a refusal rather than a quietly-kept
  note. Manual entries age on the same clock as automatic ones, so a human
  confirmation buys no exemption from going stale.
- **The hazard registry refuses destructive GitHub remote operations and a force
  push spelled as a refspec** (iss-159, iss-148). Three shapes that verdicted
  `allow` now block. `gh repo delete` destroys the remote copy of a repository
  and everything kept with it — issues, pull requests, releases, review history —
  and nothing an agent can run brings any of it back, so the refusal names the
  human-only successor: tell the person who owns the repository, and archive it
  (`gh repo archive owner/repo`) where retiring it rather than destroying it was
  what was meant. `gh api -X DELETE repos/{owner}/{repo}` is the same deletion
  written as a raw API call, with no confirmation prompt anywhere in the way; it
  is depth-limited on purpose, so a `DELETE` deeper inside a repository — a
  branch ref, a release — is ordinary work and stays allowed. The path operand is
  normalised before that depth check — a `scheme://host` prefix, a query, and a
  fragment are dropped — so the same call written as
  `https://api.github.com/repos/owner/repo` is the same refusal; what remains
  stated rather than closed is a host that serves the API under a mount prefix
  (a GitHub Enterprise Server `/api/v3/…`), because matching a root segment
  wherever it appeared would falsely refuse
  `DELETE /teams/{id}/repos/{owner}/{repo}`, which removes a repository from a
  team and destroys nothing. And
  `git push origin +main:main` overwrites the remote branch exactly as `--force`
  does, without the flag anyone reviews for. Entry patterns gained the fields
  those shapes need, each optional and overridable per repo like the rest: a
  second-level subcommand (`gh repo list` and `gh repo delete` share their first
  level and only one of them is a hazard), a flag's SETTING rather than its
  presence (`-X DELETE` refused, `-X GET` allowed, all three spellings read and
  the case of the value ignored), an operand's path root and exact depth, and an
  operand prefix. Every new entry ships through the same admission gate as the
  rest: known-bad and known-good fixtures in the registry file itself, a 100%
  true-negative floor, and known-good at least 40% of its own corpus.
- **The plugin provisions its own binary, so a fresh install and every update
  yield a working hook surface** (itd-105, spc-21). The hooks call
  `$CLAUDE_PLUGIN_ROOT/abcd`, the plugin root is a clone of a repository that
  commits no binary, and the harness re-clones each update into a fresh
  commit-stamped cache directory — so every install and every update produced a
  plugin root with nothing to call, and each hook failed with a raw "No such
  file or directory" until someone hand-copied a binary in. `hooks/bootstrap.sh`
  closes that: committed POSIX sh, needing no abcd binary to run (the binary is
  exactly what is missing), wired as the FIRST `SessionStart` hook so it lands
  before the binary-backed ones in the same event. It downloads the latest
  release binary for the host platform plus `checksums.txt`, verifies the
  SHA-256 against the manifest, and installs it with an atomic rename from a
  temp directory on the same filesystem — a mismatch or an absent manifest line
  deletes the download and refuses, so a corrupted or unpublished artefact never
  reaches the binary path. The trust bar is the README one-liner's: same-origin
  checksums, with `go build ./cmd/abcd` documented as the full-trust route. The
  script fetches from two hardcoded origins and offers no way — no environment
  variable, no flag, no branch — to point it anywhere else, and it pins HTTPS
  including redirects on every request unconditionally: the binary and the
  `checksums.txt` that verifies it come from one origin, so anything able to
  name that origin would supply both the payload and its own manifest, and what
  is installed then runs unattended as the Bash shell guard on every tool call.
  Pinning the transport is not enough on its own, because `curl` reads a
  configuration surface the command line knows nothing about: every fetch
  therefore passes `-q` as its first argument, so `$CURL_HOME/.curlrc` and
  `$HOME/.curlrc` are never loaded — one `connect-to` or `resolve` line there
  re-points the connection while the URL still reads `https://github.com/…`, and
  the checksum then verifies the substitute against its own manifest. The names
  `curl` reads without being told to are removed from the environment before the
  first request for the same reason: the proxy variables (`HTTPS_PROXY`,
  `ALL_PROXY` and their lowercase forms, plus `HTTP_PROXY`/`http_proxy`) and the
  certificate-authority overrides (`CURL_CA_BUNDLE`, `SSL_CERT_FILE`,
  `SSL_CERT_DIR`) that would make such a route succeed on TLS. **The accepted
  cost: a machine that can only reach the network through a proxy does not
  bootstrap automatically** — install the release binary by hand or build from
  source with `go build ./cmd/abcd`, both of which the refusal message names. A
  plugin root that already holds an executable binary exits on one file test
  with no network, so steady-state sessions pay nothing; concurrent sessions
  serialise on an atomic `mkdir` lock whose loser exits quietly and whose stale
  remains (older than ten minutes, from a killed run) are broken and retaken. A
  lock that cannot be taken and is not there afterwards is not a lost race —
  the plugin root is unwritable, or something that is not a directory occupies
  the lock path — and that says so out loud instead of sharing the loser's
  silence, because it repeats every session and nothing else would report it. A
  platform outside the released matrix — darwin and linux on amd64 and arm64 —
  is reported, not retried: it states the matrix and changes nothing.
  Every failing path prints one plain-language message naming what is missing,
  what it costs (hooks cannot run, the shell-hazard guard is inactive and
  commands run UNGUARDED), and the three ways out; `abcd ahoy`'s guard health
  names the same script and its recovery step, so one fault has one story
  wherever it is read. Every message the bootstrap has for a person — the
  unsupported-platform statement and the one-time `abcd ahoy install`
  suggestion included — goes to stderr with a non-zero (non-blocking) exit,
  because a SessionStart hook's stdout becomes model context while only a
  non-zero exit puts its stderr in front of the human who can act on it. The
  two binary-backed `SessionStart` commands that follow the bootstrap check for
  the binary first, so a session that begins before one exists reports the gap
  in the same plain language instead of a raw "No such file or directory".
  Every message strips control characters from the values it echoes — a
  plugin-root path, `uname`'s answer, the release tag read off a redirect — so
  an escape sequence in one of them cannot recolour or visually rewrite a
  message whose whole job is to be believed.
- **A binary at a different commit from the surface it serves says so at session
  start** (itd-105, spc-21). The plugin surface tracks the repository tip while
  the newest binary is the last tagged release, so a fix can merge without a
  release cut and leave a session running old-binary logic against new-surface
  expectations. The bootstrap records what it installed in a `.binary-meta` file
  beside the binary — release tag, release commit, the SHA-256 it verified the
  binary against, fetch time, and the plugin commit it provisioned for, written
  by the same atomic rename the binary gets — and the session-start hook renders
  one line when the plugin commit and the release commit differ. The line names
  both directions the difference could run in and asserts neither, because
  comparing two commits establishes that they differ and never which is ahead.
  What the bootstrap could not resolve it records as `unknown`, and a commit
  that is not forty lowercase hex characters — unresolved, or truncated by a
  crash mid-write — produces no line at all: a skew notice that guesses is worse
  than no notice. The plugin commit comes from the cache directory's name, which
  is an assumption about the harness this repository cannot verify, so the raw
  basename is recorded beside the gated value: if that naming ever changes, the
  notice goes quiet for everyone and `.binary-meta` is the one place that says
  why. The release tag is sanitised before it is rendered, being the only value
  in the line that arrives unchecked from off the machine.

### Changed

- **`abcd ideate record` files its verdict record where dated research notes
  live.** The record it writes is a dated research note by spc-18's own
  reasoning, and `research/README.md` files those under `notes/`; it was landing
  in `research/` root, so the verb was a standing producer of a convention
  violation the record then had to clean up by hand. It now writes
  `.abcd/development/research/notes/<date>-ideate-<slug>.md`. The path is still a
  constant, not a parameter — a configurable target would let a verdict land
  somewhere no future session looks.
- **The intent tree's schema rules stop honouring the `superseded/` lint
  exemption** (iss-39). Being historical excuses a record from how it is
  WRITTEN — the banned tokens, the persona roster — never from being
  well-formed. The exemption used to reach the intent-lifecycle schema too, so
  the `superseded/` bucket excused its own records from the one rule that
  checks a supersession is recorded: two intents sat there carrying a prose
  note and no `superseded_by` field at all, invisible for as long as the
  exemption held. Both rules that read the intent tree — `intent_lifecycle` and
  `intent_impact_valid`, which share one scan of it — now run everywhere,
  `superseded/` included; if you arm `intent_impact_valid` with `exempt_paths`,
  an exempt record carrying an illegal `impact:` value is a finding on upgrade
  where it was silent before. The spec-store rules (`spec_lifecycle`,
  `spec_id_unique`) still honour the exemption as before — widening those is
  separate work. The new `record_schema` is cross-store and never consulted the
  exemption at all.

### Fixed

- **The README layout line says where the development record travels**
  (iss-43). `.abcd/` was described as "never shipped", which holds for the
  released binaries alone: a marketplace install takes the repository root, and
  every release carries an auto-generated source archive, so both hold the
  directory. The line divides on the real boundary — any repository checkout
  against the released binaries — and the section on marketplace installs names
  those source archives alongside the binaries and checksums a release
  publishes.
- **The installed plugin surface is the surface the documentation describes**
  (iss-44, iss-160, iss-161, iss-162). The verb files lived in
  `commands/abcd/`, a subdirectory named after the plugin itself, and a harness
  maps each `commands/` subdirectory to a namespace segment — so every verb
  registered as `/abcd:abcd:<verb>`, the plugin name twice, and each documented
  `/abcd:<verb>` was an unknown command. The verb files move flat into
  `commands/`, which also makes the surface's own next-step guidance runnable:
  it already spelled `/abcd:<verb>` throughout, so it was correct prose about a
  name nothing registered. `commands/README.md` shipped as a spurious
  `/abcd:README` because the loader reads every markdown file under `commands/`
  as a command, requiring no frontmatter and exempting no name; the directory's
  documentation moves out of the auto-discovery root into the brief's surface
  registry, which already enumerates the same surface. `/abcd:ahoy` reaches the
  sub-verbs the binary registers — `install`, `uninstall`, `doctor` and
  `dry-run` each have a section, and `identity-check` an explicit note saying
  why it stays CLI-only — where the command file previously drove only the bare
  read-only detect. Every "the `abcd` binary is not on `PATH`" remedy named
  `make build`, which cross-compiles `bin/abcd-<goos>-<arch>` and never a
  PATH-resolvable `abcd`; each now names the `go run ./cmd/abcd …` fallback the
  same paragraphs already carried. And `abcd memory ask` run from a plain
  terminal no longer heads its output with a plugin slash command: the renders
  live in the transport-agnostic core, so they name the binary invocation and
  stay true whichever front door produced them. A surface-parity test holds all
  of it — the command surface is one flat level of markdown commands and
  nothing else, every binary sub-verb is reachable from its command file or
  carries a scoping note, and no remedy offers a build that cannot put `abcd`
  on `PATH`.
- **The developer docs describe the gate suite that actually runs** (iss-37).
  `AGENTS.md`, `README.md` and `CONTRIBUTING.md` name the three lint gates
  `make preflight` runs (`lint-reviews`, `record-lint`, `docs-lint`) alongside
  build, vet, test and the race-enabled internal tests; `AGENTS.md` and
  `CONTRIBUTING.md` attribute the format gate to CI's own `gofmt` step rather
  than to preflight; and the `ci.yml` step comment states that the record-lint
  step blocks.
- **The record can say what has been delivered, and the brief's later-phase list
  is derived again** (iss-41). Two entries credited an intent that never left the
  uncommitted bench: the v0.1.0 `abcd docs lint` entry cited `itd-60`, whose
  deterministic layer shipped while its semantic layer is still five open
  questions, and the v0.2.0 `abcd audit` entry cited `itd-85`, which shipped
  whole and was never promoted. Both entries now describe the delivered
  capability without the citation, and `intents/README.md` states the rule the
  new `delivery_state` gate holds: leaving `drafts/` is what represents delivery,
  and nothing else does. `itd-85`'s missing promotion is `iss-180` — it is
  blocked on the `shipped/` schema, which wants a spec id the audit verb has
  never had. The brief's canonical later-phase list, which claimed to be derived
  from `drafts/` and not hand-counted, had drifted nineteen entries: three intents
  it still listed had moved to `planned/`, `shipped/`, and `superseded/`, and
  sixteen captures since the last hand edit were missing. It is regenerated and
  now sits inside an `index_drift` marked region, so the claim is enforced rather
  than repeated. The four later-phase items that never had an intent id move out
  of the derived list, which could not have contained them.
- **One canonical glossary, and its index is derived** (iss-40). The record held
  two artefacts each calling itself the glossary: `.abcd/development/brief/glossary/`,
  a directory of per-term files with the frontmatter the `GL002` forbidden-synonym
  rule reads, and `02-constraints/04-naming.md`, whose vocabulary-registration
  section declared that terms are registered in *it*. Nothing said which one won
  for a given term, so "the glossary" resolved to two places. The naming file now
  states the split it actually implements — the glossary directory holds
  cross-cutting prose vocabulary, that file's own tables hold the naming
  convention, controlled enums, and spec-pinned reserved names — and stops
  claiming to be a glossary; its ~60 reserved-vocabulary rows are untouched,
  because a closed enum is not a glossary term. The `VR001` descriptions that
  carried the old framing across the brief and itd-37 are corrected with it.
  The glossary's own index was stale in the way a hand-kept index always is: a
  whole bounded context (`distribution/`, three terms) existed on disk and
  appeared in neither the context list, the directory tree, nor the term index.
  Both blocks are now RENDERED from the term files by `internal/core/glossary`
  and held to them by a drift test, so a term file that lands without an index
  row fails the build — the same generate-and-gate shape the brief↔lifeboat
  mapping table already uses. The README also promised a JSON schema
  (`internal/core/schema/terminology.schema.json`), a CLI verb
  (`abcd lint terminology`), and a config allowlist key
  (`terminology_exclude_files`), none of which exist; it now describes what does
  — the frontmatter tables as the shape's own specification, `GL002` through
  the record-lint gate, and the index drift gate — and says plainly that neither is a
  full schema validator. `glossary/core/brief.md` no longer calls the brief
  "immutable once approved", which contradicted adr-5's living-record decision,
  and the brief's own navigation table and directory tree now list `glossary/`,
  which the generated brief↔lifeboat mapping had been alone in knowing about. A
  public banlist entry (`names/record/glossary-self-identification`) blocks the
  retired self-identifying phrase from returning to the published surface.
- **The plugin root is resolvable when abcd runs through the PATH symlink
  `ahoy install` itself pins** (iss-170). Resolution falls back to walking the
  executable's ancestors for a `hooks/` directory, but the executable path was
  taken as invoked rather than canonicalised — and the installed layout puts a
  symlink on PATH (`/usr/local/bin/abcd` -> `<plugin-root>/abcd`), so the walk
  climbed `/usr/local/bin`, `/usr/local`, `/usr` and never reached the plugin
  root (the walk's own guard excludes `/`, so it was never a candidate either).
  The path is now resolved through its symlinks before the walk — falling back
  to an absolutised form of the original path, then the original path itself,
  only if resolution errors, which `os.Executable` never does on a shipped
  platform, so no case that worked before can regress.
  The gap was invisible inside the harness, where `CLAUDE_PLUGIN_ROOT` is set and
  answers first; it appeared in a plain shell, on exactly the layout the
  installer writes. Linux is unaffected — `os.Executable` already resolves
  symlinks there; the unresolved path this fix accounts for is macOS's.
- **Two frontmatter-parser defects that silently dropped a memory page's
  provenance** (iss-30). Both were found by the detectors written for that
  issue's last acceptance instances, and both broke the same invariant the parser
  documents at the top of `internal/core/memory/yaml.go`: what the writer emits,
  the reader gives back. (1) A block scalar opened with `key: |` and left without
  an INDENTED body took the next unindented line as its content and went on
  consuming the rest of the document — every later key, `source` and its hashes
  among them, vanished into that value with no parse error. The block's body must
  be indented deeper than the line that opened it; an unindented line now ends an
  EMPTY block and is read as the top-level key it is. (2) The dumper decided a
  string needed quoting on `\n` and `\t` but not `\r`, so a bare carriage return
  went into the YAML region raw — and since the reader normalises `\r` to `\n`
  before splitting lines, a value carrying `\r---` re-read as an early
  frontmatter terminator, pushing the keys below it into the page body. A page
  written that way reported a successful ingest while reading back with no source
  hashes at all, which is the state the reconcile/repair path treats as an
  orphan. `\r` now triggers the same quoting as `\n` and `\t` (the escape side
  already emitted `\r` correctly). Defect (2) was reachable from distiller
  output alone, so a page's provenance could be stripped without any
  hand-editing; defect (1) needs a hand-authored or externally-written page
  (a bare `key: |` cannot survive the dumper's own quoting of `|`).
- **`ahoy install` writes a `.gitignore` block that matches the tier layout it
  documents** (iss-169). The managed block ignored a root-level `.work/` under
  both visibilities — a path the three-tier layout does not have — while never
  naming `.abcd/.work.local/`, the one tier that must be gitignored. So a fresh
  install ignored nothing that existed and left the local-ephemeral tier tracked:
  precisely the state `abcd audit`'s `three-tier-layout` rule then reports as an
  error, the installer and the auditor disagreeing about the same convention. The
  block now follows the brief's visibility table exactly — a private repo ignores
  `.abcd/.work.local/` alone, because the rest of the `.abcd/` namespace is meant
  to be committed; a public repo ignores `.abcd/` outright, one switch with no
  per-subdirectory exceptions, plus the legacy root-level `memory/` snapshot. An
  existing repo carrying the old block needs no migration step: the block reads
  as drift, `abcd ahoy` reports it, and one apply replaces it, leaving the
  repository's own ignore rules untouched. A repository still on the historical
  root-level `.work/` layout stops ignoring `.work/` when the block refreshes;
  the layout migration in `/abcd:prepare-this-repo` is the path off that state.
- **The `PII` rules domain fires on network work, and says never to commit a
  hostname or an address** (iss-156). Its recall keywords were the vocabulary of
  credentials — secret, token, credential, pii, redact, hostname, email — so a
  session investigating a mesh VPN's reachability, a firewall rule, or an
  address in a network config matched nothing and the hook injected nothing.
  The keywords now cover that context — `ip`, `ips`, `ipv4`, `ipv6`, `vpn`,
  `tailscale`, `tailnet`, `wireguard`, `firewall`, `network`, `reachability`,
  `reachable`, `unreachable`, `dns`, `ssh`, `subnet`, plus the `mac address`
  phrase alias — and
  one new rule line forbids committing hostnames, IP or MAC addresses, and other
  live network identifiers: redact or omit them, and reach for a reserved
  documentation value (RFC 5737, RFC 3849, RFC 2606, RFC 7042 — the same set the
  audit privacy-hygiene rule cites) only where an illustrative
  example is actually needed. That rule previously existed only in a repo's own
  instructions file, which meant the one discipline this domain most needed to
  state was the one it never said — an agent could recall `PII` and still read
  nothing about the machine identifiers in front of it. Recall matching is
  word-bounded already, so the bare `ip` keyword matches a standalone token and
  never the middle of a word such as "script" or "zip"; the plural, the
  version-qualified forms and the `-able` adjective need their own entries
  because the stemmer has a three-character floor and does not bridge
  `-ability` to `-able`. `mac` is an alias phrase rather than a bare keyword so
  that an Apple Mac does not recall the domain.
- **`abcd audit` flags local-tier artefacts sitting in a committed tier**
  (iss-155). The `three-tier-layout` rule verified that the committed tiers
  exist and that `.abcd/.work.local/` is gitignored, but never the reverse
  containment: a `NEXT.md`, `scratch/` or `logs/` placed directly in
  `.abcd/work/` or `.abcd/development/` passed clean — which is exactly how a
  handover file carrying machine-local detail rides a committed tier into
  public history. Those three names are the local-ephemeral tier's
  conventional contents, so their presence in a committed tier is now an
  error, one finding per misplacement, each naming the offending path and
  fixing it with a move to `.abcd/.work.local/`. Presence is checked on the
  filesystem, like the tiers themselves: an untracked `NEXT.md` in
  `.abcd/work/` is one `git add -A` from being committed, and the audit
  should say so before that happens, not after.
- **Network identifiers are detected, redacted and audited — one pattern set,
  three surfaces** (iss-154, iss-157, iss-125, iss-153). The scanner carried
  token-shaped secrets and identity matchers but nothing for addresses or
  hostnames, so a lifeboat pack or launch bundle carrying a tailnet address and
  device names shipped clean, a stored transcript kept a LAN hostname verbatim,
  and `abcd audit` passed the whole class in silence. The detector is an
  allowlist inversion rather than a leak-recognition heuristic: because every
  illustrative identifier in a committed file comes from a reserved range, the
  small closed set of values that are ALLOWED is what a pattern can recognise,
  and everything outside it is a finding. Allowed are the documentation ranges
  (RFC 5737, RFC 3849, RFC 2606/6761, RFC 7042), device names derived from the
  persona registry, and the values that name no individual host at all —
  loopback, unspecified, netmasks, masked CIDR prefixes, and the IANA
  special-use ranges for link-local, multicast, benchmarking, protocol
  assignments and the NAT64 well-known prefix. Flagged is what identifies
  private topology: private ranges, CGNAT/tailnet, IPv6 unique-local, 6to4,
  public unicast, LAN suffixes (`.local`, `.lan`, `.fritz.box`) and
  device-hostname shapes. The set is built once and folded into the scanner's
  defaults, so Stage-1 redaction and the launch/lifeboat scan inherit it and the
  audit rule consults exactly the same patterns — the surfaces cannot disagree
  about what a leak is. Addresses are hard_fail; the two hostname shapes are
  warn, and the audit surface carries that split through rather than flattening
  it. A line carrying `abcd-audit:allow` stays exempt, so a deliberately
  illustrative value needs no weakening of the patterns. An identifier is masked
  WHOLE — to a readable placeholder in redacted text, and fully starred in a
  serialised finding — never to the head-and-tail fingerprint a credential gets:
  on a MAC or a hostname that fingerprint preserves the vendor bytes and the
  head, which is enough to re-identify the machine the masking was meant to hide.
  The two hostname shapes tell a host from source code, because Stage-1
  redaction rewrites every finding and a false positive there corrupts a stored
  transcript: a mixed-case suffix where code puts a value (`zone := time.Local`),
  a selector position (an assignment target, a block head, a call) and a
  determiner before a device noun ("a synology-nas") are all read as code or
  prose rather than machines. Mixed case on its own exempts nothing — a shifted
  key in a command or a URL would otherwise be a bypass anyone could type — and a
  fixture host must be spelled the way the persona registry spells it, in lower
  case, because a capitalised given name in front of a device noun is how macOS
  names a real person's machine. A digest is told from an address by the length
  of the colon-separated run around it, counting only the groups that carry hex:
  an address is eight of them and may sit beside one more (the port a tool
  prints), while the shortest fingerprint is sixteen. A
  repo that wants the hostname shapes to block raises their severity in
  `.abcd/config/pii.json`, and `abcd audit` reads that merged set, so the
  override reaches the surface that reports it. The transcript store's
  verification rescan refuses the write on ANY surviving identifier, not only a
  hard_fail one, so a warn-severity hostname cannot reach disk in silence, and
  the refusal it prints names the surviving kinds rather than a severity it does
  not gate on.
- **`/Users/Shared` and `/Users/Guest` stop reading as usernames** (iss-153).
  privacy-hygiene flagged every segment under a `/Users` root, so the macOS
  system directories that live there were reported as though they named a
  person, taxing product code that legitimately writes to one. The exemption is
  narrow: it is scoped to the `/Users` root, it covers the system directory
  itself and not what sits beneath it (a name nested under one — `Shared/<user>`
  — is still a user, and still flags), a segment that merely begins with a
  system-directory name is still a leak, and an empty or dots-only segment in
  between (`Shared/../<user>`) restores no shield. The audit rule holds those
  terms for both spellings it matches, the POSIX one and the Windows one — and
  because Windows accepts either separator within one path, a name written after
  a forward slash inside a Windows path is read as the nested name it is; the
  scanner's own identity matcher shares the allowlist for the POSIX paths it
  recognises, which are the only ones it has ever matched.
- **A wrapper carrying its own flags no longer defangs the hazard entry behind
  it** (iss-148). Of the
  matcher's gaps this was the one a facilitator would reasonably assume was
  covered: only the wrapper NAME was stepped over, so `sudo <hazard>` was seen
  and `sudo -u bob <hazard>` was not — `-u` was read as the command name, and one
  extra token turned an entry the registry does describe into an allow. The same
  held for `env -i` and `time -p`. A wrapper's own arguments are now stepped over
  with it, off two explicit tables: the flags each wrapper documents as taking a
  value, and the mandatory operand that no flag stepping can reach —
  `timeout [OPTIONS] DURATION COMMAND...`, where `timeout 30 rm -rf /` read as a
  command called `30`. `xargs`, `timeout` and `exec` join the wrapper set they
  were missing from. What stays unseen is stated rather than implied: a wrapper
  outside the known set, a value-taking flag the per-wrapper table does not
  name (a bundled `sudo -Hu bob`), where the miss is a non-match and never a
  false block, and a backtick command substitution, which stays a disclosed v1
  gap: the fourth part of iss-148 was attempted on this branch and reverted, and
  the issue stays open on it alone.
- **The guard no longer treats an arithmetic shift as a here-document, so a
  command after it is no longer silently unchecked** (iss-184). An unquoted
  arithmetic left shift with an identifier operand (`$((1<<shift))`) parsed
  as a heredoc delimiter; the tokenizer then scanned for a closing line and,
  finding one — even one an attacker supplies on purpose — consumed every
  line up to it as unchecked body text, so a later `git push --force` or
  `rm -rf` never reached command position and the guard returned an allow
  verdict with no error and no signal at all. The delimiter word is now
  recognised as never real when a bare `(` or `)` immediately follows it
  with no separator (the shape `$((expr<<ident))` always produces), so the
  arithmetic expression is read correctly and the rest of the command is
  checked normally regardless of what later lines contain. A genuinely
  unterminated heredoc (a real delimiter whose closing line never appears)
  still surfaces as an unparsable command rather than silently swallowing
  the rest of the input, the same error class an unterminated quote already
  uses.
- **The secret scanner now detects a fixed-length secret token that
  immediately abuts another, same-family or not, with no separator, instead
  of silently missing it** (iss-185). Every bundled secret pattern anchors
  its start on a leading `\b`; when two such tokens are concatenated with no
  separating byte, the byte just before the second token is itself a word
  character — the first token's own last byte — so that boundary can never
  hold and the second token was never matched at all. Because detection
  missed it, `Redact` left its whole body raw in the output, and the
  fail-closed residual re-scan that stage-two history capture relies on
  reported the redacted text clean anyway, letting a live secret reach disk.
  Fixed at the scan pass: immediately after each match, every pattern's
  `\A`-anchored, `\b`-stripped variant is tried (within a small bounded
  window, so one attempt can never cost more than a constant amount of work
  regardless of what follows it) at the exact byte offset where the match
  ended — anchored by the adjacency itself rather than by `\b`, so it cannot
  introduce a false match anywhere else in the line. A pattern whose
  quantifier is open-ended rather than fixed-length can still greedily
  consume into a following token before this recovery ever runs; that is a
  separate, broader gap, tracked as iss-188.
- **The secret scanner now also detects an abutting token whose leading bytes
  the preceding pattern's greedy quantifier had already swallowed** (iss-188).
  A pattern with an open-ended length bound consumes as many class-matching
  bytes as it can find, including the next token's own prefix when those bytes
  fall in the same character class — so the boundary between the two tokens
  sits before the reported end of the match, where the adjacency probe above
  never looks. Two concatenated GitHub PATs were reported as one over-long
  finding and the second token's tail survived redaction raw, with the
  fail-closed residual re-scan reporting the output clean, so a live
  credential still reached disk. Before a match's end is accepted as final,
  the scan now walks back over a bounded window looking for a cut where the
  shortened match is still valid for its own pattern and another token can
  begin, and probes there as well. Whether a pattern needs that search is
  decided from the pattern itself — one whose match cannot survive losing a
  byte has a rigid length and is skipped — so a pattern added later is covered
  without being annotated. The backward window, like the forward one, is a
  small fixed size and candidates come from one combined probe over the whole
  pattern set, so the work done per match never scales with what follows the
  match — a legitimately huge match (a base64 blob, a minified line) keeps the
  whole scan linear in the length of the line rather than quadratic. The
  recovery is bounded, not exhaustive: a recovered token longer than the probe
  window is still truncated to it (or, for a pattern whose required separators
  fall outside the window, missed), so an abutting token behind one of those is
  not yet covered — tracked as iss-190.

## [0.4.1] - 2026-07-28

### Added

- **`abcd identity` — one canonical identity block, and every surface held to
  it** (itd-102, spc-19). A project's positioning fragments silently: the README
  strapline, the package or plugin manifest description, and the conventions
  file's opening are edited at different moments until three surfaces tell three
  stories (the recorded iss-143 drift, which is this check's acceptance corpus).
  A repo now records one canonical markdown block — `- **Title:**`,
  `- **Tagline:**`, and an optional, wrappable `- **Pitch:**` under a recorded
  heading — and `.abcd/positioning.json` records only where that block lives, how
  loudly the family reports, and which surfaces render from it. Markdown stays
  the single source of truth. The registry is data, not branches: a surface names
  candidate files (the first present wins, so one entry covers several manifest
  formats), a locator (a capture-group regexp or a top-level JSON field), the
  block fields it must carry, and the template a proposal renders from; the three
  defaults are the README strapline, the manifest description, and the
  conventions opening, and a declared list replaces them so nothing is registered
  silently. A new `identity-positioning` rule runs the check on **every**
  `abcd audit`, naming the file, the exact drifted line, and the canonical line it
  should carry — warn-tier by default (it highlights, it never gates) and
  upgradeable per-repo to blocker. `abcd identity` renders the block and each
  surface's verdict; `abcd identity render` prints the proposed correction as a
  unified diff and **writes nothing** (autonomous rewriting is permanently out of
  scope — adopting a proposal is always the maintainer's move); `abcd identity
  init` records the block and the pointer at onboarding, adopting an existing
  block rather than re-interviewing over it. `/abcd:prepare-this-repo` gains the
  interview, detect-first. Every path the registry names is read and written
  inside an OS-enforced containment root, so an audited repo that commits a
  symlinked directory cannot make the check read a file the repository does not
  own and quote it into the report.

- **`/abcd:ideate` — the idea-admission gauntlet** (itd-104, spc-18). A big,
  unproven idea can be put through three legs before it becomes a record entry:
  primary-source research (each load-bearing claim checked against its **primary**
  source, never a secondary citation), a grill against the existing record, and an
  adversarial review that is fresh-context, off-policy, and receives the idea as an
  artefact of unknown authorship. The legs are host work; `abcd ideate record
  <idea-slug> --verdict-json <file|->` is the deterministic frame that validates
  them and writes the durable verdict — the dated record under
  `.abcd/development/research/` plus one pointer line in `.abcd/work/DECISIONS.md`.
  The verdict is recorded **whether the idea survives or dies**, and its rejected
  alternatives may be empty only behind an explicit marker, because silence and
  "nothing was weighed" read the same to a session tempted to re-propose the idea.
  Every record-grill hit is **cited by id and proved to resolve** in the
  repository: an id naming no record refuses the whole verdict and names the id.
  The legs travel as an ordered array so "three legs, in order" is checked rather
  than assumed, and refusals are whole-document — nothing is written unless
  everything validates. Ideate is **optional and never a gate**: the `intent` and
  `capture` routing help names it for big unproven ideas, and nothing requires it
  or warns when it is skipped.

- **`abcd guard` — the shell-hazard guard, wired into a live session** (itd-103,
  spc-16). `abcd guard check --command "<line>"` evaluates one candidate command
  against the hazard registry and reports allow, warn, or block: a blocker exits
  1 and answers with the plain-language why and the safe successor, a warn exits
  0 with the warning rendered, and a guard that cannot be evaluated at all exits
  2 rather than letting silence read as clearance. `abcd guard hook` is the host
  adapter: it reads a pre-tool-use hook payload, refuses a matching command with
  the successor as the block message, and lets everything else through. The
  installed hook entry wraps the binary call so a missing or broken abcd **fails
  open, loudly** — the command runs and the session carries an unmissable
  UNGUARDED warning, never a silent no-op and never a stuck session. `abcd ahoy`
  gains a `guard:` line reporting the three things that can independently be
  false — hook installed, binary reachable, registry loadable — plus a
  deliberately disabled registry, so a broken guard is visible from outside the
  session too. Every unguarded state is loud, including the deliberate one: a
  registry switched off in `.abcd/guard.json` makes each command it lets through
  carry the warning, so "off" can never pass for "clear". Per-repo overrides live
  in that one file and nowhere else — no flag, environment variable, or prompt
  disarms the guard for a session, so the change lands in a diff. An allow means
  no entry matched, never that a command is safe: a hazard reached another way —
  a string handed to an interpreter (`eval`, `sh -c`), a launcher the guard does
  not step over, a backtick substitution, or a form no entry describes — is not
  seen. Coverage is what the registry names, and the command reference says so.
  A registry that is switched off answers `abcd guard check` with a fault rather
  than a clearance, so a script using the verb as a gate cannot be waved through
  by an edit to `.abcd/guard.json`.
- **`abcd launch scaffold` — the changelog-driven release-gate scaffolder**
  (itd-93, spc-14). Writes the fixed release machinery into a managed repo that
  lacks it: `.github/workflows/release.yml` (verify → build → publish, the verify
  gate armed against the reviewed **content** commit so the first public release
  cannot hit the receipt-vs-tag self-reference), `.github/workflows/auto-release.yml`
  (newest dated CHANGELOG heading → tag that commit → call `release.yml`), and the
  adr-37 runbook — wired to the repo's own default branch and Go version,
  `GITHUB_TOKEN`-only and injection-safe. The workflows ship from a **single
  embedded template** that abcd-cli's own release workflows are regenerated from
  (self-scaffold parity, proven by a byte-exact test), so every abcd release
  exercises the exact machinery a managed repo receives. The scaffolded
  `release.yml` carries a `workflow_dispatch` **rehearsal** that arms the full gate
  against a simulated changelog roll and reviewed-content commit and publishes
  nothing — a green rehearsal is the runbook precondition for the first real
  release. A bare repo with no semantic detector degrades cleanly to the
  deterministic gates and a generic build. The verb is idempotent and fail-safe: a
  re-run on current machinery is a no-op, a hand-edited file is refused rather than
  clobbered (unless `--confirm`), and it refuses rather than half-writing.
- **A public terminology crosswalk at `docs/reference/terminology.md`** (itd-100).
  One reference page maps 26 established agentic-AI terms — protocols, the core
  loop, context, safety, governance, operations — to abcd's position on each:
  USES (naming the native verb or principle), ADAPTS (the sharper native name and
  why), REJECTS (with the recorded reason), or WATCHING (with the record id).
  Every established definition carries a footnote citation to a primary source
  (specification, standards body, DOI-bearing paper, or origin engineering doc);
  every abcd claim is grounded in the committed record. Vendor names appear only
  inside citation footnotes, keeping the page body host-agnostic.

- **`abcd ahoy install --dev` — a track-latest dogfood install mode** (iss-75).
  Normal `ahoy install` symlinks the pinned built binary, so tracking live
  development meant hand-rolling a `~/.local/bin/abcd` wrapper that ran
  `go build -C <repo> && exec` on every call. That manual workaround now dies:
  `--dev` installs a shim at the same `PATH` target that rebuilds abcd from the
  source tip on every invocation and execs the fresh binary. A broken build fails
  loudly and never execs a stale binary (loud-staging). `abcd ahoy` status reports
  the mode as `install: dev (tip build)`, detected from the installed shim itself
  (never recorded in the tracked repo config, so it can never go stale), so a dev
  install is never invisible. Installing over an existing
  install applies-as-update in either direction — `--dev` replaces the pinned
  symlink with the shim, a plain re-install restores the symlink — and a foreign
  occupant is still never clobbered.
- **Record-id minting now sees every branch, and a spec-id uniqueness lint closes
  the class** (iss-115, iss-120). Sequential ids (`iss-N`, `itd-N`, `spc-N`) were
  minted from the local working tree only, so two branches cut from the same base
  silently minted the same next id — invisible on each branch and surfacing only
  at merge. Minting now folds in the highest id committed on every local and
  remote-tracking branch (a single canonical refs-union scan), so once one branch
  commits an id, the other mints past it. When git cannot be read over a present
  repository the mint degrades to working-tree-only and says so loudly on stderr
  (never a silent fallback); a directory that is not a repository has no branches
  to collide with and mints quietly. The residual window — two branches that both
  mint before either commits — is caught by the record-lint uniqueness rules on
  the merged pull request, which now cover spec ids too: the new `spec_id_unique`
  rule flags every file claiming a duplicate `spc-N`, mirroring the existing
  `issue_id_unique` and intent-id guards.
- **`abcd capture resolve` and `abcd intent "<text>"` can now stamp a product
  `impact`** (iss-117). A resolved issue and a shipped intent are in the release
  set, so the `issue_impact_valid` and `intent_impact_valid` record-lint blockers
  require a valid `impact` on those records — but the verbs that mint them had no
  way to set one, so the tool's own path produced records its own gates rejected.
  `capture resolve` now takes a mandatory `--impact <additive|breaking|fix|internal>`
  (there is no default: an absent or misspelled value is refused, not guessed),
  and `abcd intent "<text>"` takes an optional `--impact <additive|breaking|fix>`
  that is stamped onto the seeded draft and travels unchanged through planning to
  `shipped/`. `internal` is rejected on an intent (a press-release-first intent is
  user-facing by definition). `capture wontfix` is unchanged — a non-action ships
  nothing, so `wontfix/` carries no impact.

### Fixed

- **Untrusted prose can no longer open raw HTML in a record abcd writes.** The
  shared cleaner every host-delegated ingest routes through — the release
  changelog ingest, the lifeboat synthesis writers, and the ideate verdict —
  neutralised newlines and HTML comment markers but left a bare tag intact. In
  CommonMark a `<` followed by a letter, `/`, `!`, or `?` opens an HTML block, and
  several of those block types run to the end of the document: a single
  `<script>` in one model-supplied field made every later section of the record
  render as inert text inside an unclosed element, while a forged section above it
  rendered normally — so an artefact whose whole value is that a later session
  trusts it could hide its own evidence. Every tag opener is now broken apart in
  the one canonical primitive, so the fix lands at all three boundaries at once.
  The neutralisation runs **after** terminal sanitisation, which closes a second
  hole: sanitising substitutes `?` for a masked rune, so `<` before an escape byte
  previously became `<?` — a processing instruction — after the old ordering.
- **The disembark probe's recursive file walk is bounded per directory, opens
  each child in O(1), and skips the common ecosystems' dependency trees**
  (iss-112, iss-114, iss-116). The walk now reads every directory with a bounded
  `ReadDir` (the same 50 000-entry guard `ListDir` uses), so a single directory
  of millions of entries can no longer balloon memory before the file cap
  applies. It holds a sub-root per directory (`os.Root.OpenRoot`) instead of
  re-resolving every path from the containment root one component at a time, so a
  deep tree costs O(entries) rather than O(entries × depth) — a 48 000-directory
  depth-30 tree walks in ~1.4 s where the old walk took ~7 s, and the cost is now
  independent of depth. The `os.Root` containment guarantee is unchanged: a
  symlink is still refused rather than followed out of the tree. The skip set
  widens beyond Node and Go to the common dependency, cache, and build-output
  trees — Python (`.venv`, `venv`, `.tox`, `__pycache__`), Rust and generic
  build output (`target`, `build`, `dist`), and CocoaPods (`Pods`) — so a
  vendored `TODO` is no longer cited as the project's own open question, and a
  large dot-prefixed dependency tree can no longer exhaust the walk cap before
  the project's own `src/` is reached.
- **The open-questions marker scan no longer reads documentation about markers as
  open questions** (iss-111). The pattern that grounds `evidence/open-questions`
  admitted a bare uppercase `TODO`/`FIXME` followed by whitespace, so on a
  repository that documents its own conventions every prose mention of a marker
  was cited as a work marker — 14 such false positives across the durable record
  (`.abcd/development/`) on this repository, all documentation, none a real
  marker, down to 3 after the fix (each an irreducible prose quotation of the
  literal `TODO:` form). `TODO` and `FIXME`
  now require a trailing `:` or `(` (the conventional `TODO:` / `TODO(alice):`
  spellings), which is how genuine markers are almost always written; `XXX`,
  `HACK`, and `BUG` still admit their conventional bare form, because they are
  rarely written as bare words in prose and carry no measured false-positive
  cost.
- **Concurrent runs can no longer drop a repo registration or delete a
  just-committed issue file** (iss-101, iss-102). Two `abcd ahoy install` runs
  from different worktrees shared one `~/.abcd/history/index.json`, and its
  registration was an unlocked load-modify-write: atomic rename kept the file
  intact but the last writer clobbered the other's update, silently erasing a
  repo entry or a re-founding lineage link. The history registry now serializes
  its load-modify-write behind an inter-process lock and re-loads inside it, so
  concurrent registrations compose instead of overwriting; the store bootstrap
  creates `index.json` with an exclusive create, so exactly one racing run seeds
  it. The re-founding lineage confirmation is still asked before the lock is
  taken — never across an interactive prompt — and the state it validated is
  re-checked under the lock, surfacing a conflict rather than writing a link the
  user approved against a stale index. Separately, the capture ledger's orphan
  sweep and its commit write now take the same ledger lock, closing a window in
  which a capture stalled more than sixty seconds could have its committed issue
  file swept away after the capture reported success. The inter-process lock is a
  single shared primitive; the capture allocator and the history registry both
  route through it.

## [0.4.0] - 2026-07-22

### Breaking

- **The record-lint banlist now requires a machine-readable successor and
  context.** Every `banned_tokens` entry must declare a non-empty `successor`
  (what to use instead of the retired token) and a non-empty `allow_context`
  (where the token is legitimately allowed); a config whose entry omits either
  is rejected at load rather than lints with a replacement that lived only in
  prose. Each finding auto-cites its successor, so the reader is told the
  replacement inline. The bundled record-lint and docs-lint banlists carry the
  new fields.

### Added

- **Generated CLI reference with a drift gate** (iss-47). `docs/reference/cli/`
  now holds `commands.md`, a per-command Markdown reference walked deterministically
  from the Cobra command tree (`cli.GenerateReference`) — usage line, summary, and
  flags for every user-facing verb, with the operator-internal hook subtree omitted.
  Refresh it with `go generate ./internal/surface/cli`; a `go test` drift gate
  regenerates the tree and fails the build whenever the committed page and the tree
  disagree, so the reference can never silently go stale. The walker is hand-rolled
  over stdlib and the existing Cobra dependency — no new module dependency.
- **`agent-observation` is now a valid `--source` value for `abcd capture`.**
  An autonomous run's self-observation had no honest surfacing channel and was
  reusing `agent-finding`. `agent-observation` parallels it ("an agent
  observed") without being tied to one run mode (iss-57).

- **`issue_id_unique` record-lint rule — a duplicate issue id is a blocker.**
  The lint pass now scans the issue ledger's three status directories
  (`open/`, `resolved/`, `wontfix/`) and flags any `iss-N` id claimed by two or
  more files, mirroring the existing intent-id uniqueness check (both share one
  `validateIDUnique` primitive). The capture allocator already rejects a
  duplicate on the reservation path, but a hand-added issue file that bypassed
  it slipped straight through until now; this is the backstop that catches it.
  Every file in a colliding set is flagged, since the linter cannot know which
  claimant is authoritative.
- **`abcd intent ready <itd-N>` — the implement-readiness gate.** A read-only
  verb reporting whether an intent may be implemented now: planned
  (directory-as-truth), enumerable Acceptance Criteria, a bidirectional spec
  link, and a spec body written past its minted stub. Every check carries a
  reason and, when failing, the exact remedy command. The exit code is the
  machine seam: 0 ready, 1 not ready (the rendered report is the output), 2
  structural fault — so an autonomous run can gate on it (step 0 of the run
  protocol) instead of re-deriving readiness from prose, and an unplanned
  intent is refused rather than improvised against.
- **`/abcd:intent` plugin command surface** (`commands/abcd/intent.md`),
  covering the full verb family — status, quoted-text create, `ready`, `plan`,
  `link`, `review`/`ingest` — plus the host-run planning interview an unready
  intent is routed to: the human confirms the press release, resolves open
  questions, and accepts, edits, or strikes every acceptance criterion before
  `abcd intent plan` is run as their sign-off act.

### Fixed

- **The published plugin now ships its agents and hooks.** The launch payload's
  include list named neither the `agents/` nor the `hooks/` surface directory,
  so the released bundle omitted both — the plugin installed without its agents
  and without its hook wiring. Both directories are added to the payload
  includes, and a bundle-completeness check now fails if any auto-discovered
  plugin-surface directory present on disk is neither included nor explicitly
  excluded with a reason, so a newly-added surface can never be silently dropped.
- **The history-store bootstrap error names the verb that exists.** When a
  transcript capture found the store's owned directories absent, the preflight
  error told the user to "run `abcd install`" — a verb that does not exist. The
  remediation now names `abcd ahoy install`, the verb that actually bootstraps
  the store (iss-58).
- **`abcd ahoy` no longer overclaims `managed-repo` for a stray `.abcd/`
  directory (iss-88).** Folder classification treated the mere presence of an
  `.abcd/` directory as a strong managed signal, so a repo with an unregistered,
  markerless `.abcd/` reported `managed-repo`. Only index registration or a
  marker block now promotes a folder to managed; a stray `.abcd/` reports
  `unmanaged-repo` (or `unmanaged-folder` outside a git repo).
- **The identity pin round-trips through the self-contained commit guard.** The
  pin was stored with Go's default JSON encoder, which escapes `&`, `<`, `>` (and
  always `"`, `\`, control characters); the pre-commit identity guard reads the
  raw bytes between the quotes with a naive parse, so an escaped value never
  matched `git config` and fail-closed a correctly configured identity (e.g. a
  `user.name` of `Marks & Spencer`). The pin is now marshalled without HTML
  escaping so `&`/`<`/`>` are stored literally, and the characters a parse can
  never read back (`"`, `\`, control) are refused at pin time with a clear remedy
  — keeping the commit guard zero-dependency rather than delegating it to a
  possibly-stale binary.
- **`abcd ahoy install` now honours an explicit config-value flag on an
  already-configured repo (apply-as-update).** Passing `--visibility`,
  `--docs-target`, `--oracle-backend`, or `--scan-deep` on a repo whose value
  was already set and valid was silently dropped: the persisted value
  short-circuited the install before the override was consulted. An
  explicitly-passed flag whose value differs from the persisted one now
  overwrites it, echoes the change (`changed: visibility: private -> public`),
  and — for visibility and docs-target — refreshes the `.gitignore` block and
  marker files so nothing is left inconsistent. A re-install with no such flag
  is still an exact no-op and never clobbers a valid value.
- **GL002 no longer fires a spurious blocker when a line has a closed inline-code
  span before a stray backtick.** `stripInlineCode` restored the entire original
  line whenever it reached end-of-line with an unpaired backtick, un-masking an
  enforced synonym that sat inside an earlier, correctly-closed span. It now
  blanks matched backtick pairs only and leaves a trailing unpaired backtick (and
  its tail) literal, so the earlier span stays masked (iss-106). Full CommonMark
  double-backtick span parsing remains out of scope.
- **`abcd intent "<text>"` no longer files a draft from a mistyped subcommand.**
  A near-miss for an intent subverb (`intent paln`, `intent lnk itd-5`) is
  refused with a did-you-mean and writes nothing, mirroring `abcd capture`'s
  guard; a genuine prose title still files. The shared typo heuristic is now
  record-id aware (`iss`/`itd`/`spc`), which also sharpens `abcd capture`.

## [0.3.0] - 2026-07-18

### Security

- **The redaction scanner no longer lets a secret survive a trailing underscore.**
  Nine hard-fail token patterns (GitHub `ghp_`/`ghs_`/`gho_`/`ghu_`/`ghr_` and
  fine-grained PATs, AWS `AKIA`, Stripe `sk_live_`/`sk_test_`) used a pure
  alphanumeric charset closed by a `\b` word boundary. Because `_` is itself a
  word character, a credential immediately followed by `_` (a JSON key, a
  concatenation, `token=ghp_..._old`) had no boundary and slipped through
  unredacted into the stored transcript. The trailing `\b` is dropped (matching
  the existing Google-key fix); the leading boundary, prefix, and minimum length
  keep the match precise. The same fix extends to Slack `xox` tokens (whose
  charset also excludes `_`) and the Anthropic/OpenAI `sk-ant-`/`sk-proj-`/
  `sk-svcacct-` keys (a minimum-length key ending in `-`), so no token pattern
  relies on a trailing word boundary.
- **Untrusted file reads are guarded against symlink-follow and unbounded
  reads.** Reads of content that can originate outside the local worktree — the
  sources-index registry, packed-lifeboat layer files, and the CLI JSON operands
  (`disembark coverage`, the memory `--pages-json`/`--page-json` transport, and
  the lesson/synthesis payloads) — now route through a single guarded primitive
  (`O_NOFOLLOW` + regular-file on the open fd + size cap, in one call). Previously
  some followed a symlink to its target's content or read an endless/oversized
  file unbounded, and a symlinked registry surfaced a raw, path-leaking error;
  all are refused consistently, closing a class of `lstat`→`read` swap windows.
- **The last three ahoy reads route through the guarded primitive, closing a
  residual read-time TOCTOU.** The hook-manifest check and the two `.gitignore`
  reads (one at the attacker-influenced working-directory boundary) each ran a
  separate `lstat`, regular-file, and size-cap check and then a distinct
  `os.ReadFile`, so a type or symlink swap in the window between the check and the
  read was not refused on the descriptor that was read. All three now read through
  the single guarded open (`O_NOFOLLOW` + regular-file on the open fd + size cap),
  and every structured signal — the manifest's reason strings and the
  `.gitignore` overwrite refusals — is preserved unchanged.
- **Machine (`--json`) output no longer leaks an absolute local path.** The
  error-only path scrub covered failures but not the success envelope, so
  `capture`, `capture resolve`/`wontfix`, and `capture list` echoed the absolute
  ledger path in their `path` field; a successful `memory ingest` recorded the
  absolute (and, for a `~/…` source, home-rooted) source path in its
  `citation.origin`; and a `memory ingest` failure on a source outside the
  working directory embedded an absolute source path the scrub could not reach.
  Every such locator is now rendered repo-relative — in machine output and in the
  persisted citation alike — so no verb emits a developer-identity path into
  machine output.

### Added

- **A one-line, checksum-verified installer in the README.** The command
  detects OS/architecture, downloads the binary and `checksums.txt` from the
  latest GitHub Release, verifies the binary's SHA-256 against the manifest
  fail-closed (a mismatch — or a binary the manifest does not list — refuses
  to install), and installs to `/usr/local/bin`. The README also documents
  the inspect-first manual equivalent.

## [0.2.0] - 2026-07-17

### Security

- **Two more git call sites are isolated — finishing the env-inheritance sweep.**
  An ultracode sweep-completeness pass found the two the earlier round missed.
  `identity.gitConfig` (the commit-identity gate) read `user.name`/`user.email`
  with the ambient environment, so an injected `GIT_CONFIG_*` could forge — or an
  inherited `GIT_DIR` redirect — the very identity the gate verifies; it now uses
  `gitutil.ScrubbedEnv` (keeping global config, like the identity probe).
  `capture.discoverRepoRoot` ran `git rev-parse --show-toplevel` with the ambient
  environment, so an inherited `GIT_WORK_TREE` redirected repo-root discovery — and
  thus where the issue ledger is read and written — at an attacker-chosen tree; it
  now uses `gitutil.IsolatedEnv`.
- **The embark/pack path guards every read of an arbitrary target repo.** Five
  reads on the lifeboat embark/pack path — `embark`'s target `CLAUDE.md`
  (`embarkMarker`), the target record compare (`classifyEmbark`), the coverage
  handoff (`readCoverageHandoff`), the pinned provenance (`readProvenance`), and the
  destination-gate provenance probe (`isAbcdLifeboat`) — used a plain `os.ReadFile`
  (three of them after a separate `Lstat`, a TOCTOU window; one checking the size
  only *after* reading it all). The source is an arbitrary, possibly hostile repo,
  so a symlinked or device/endless file could be followed or read unbounded. All
  now route through `fsutil.ReadGuarded` (`O_NOFOLLOW` + regular-file on the open fd
  + size cap), closing the swap window and the resource-exhaustion path in one call.
- **The identity probe and the ahoy git helper ignore inherited `GIT_DIR`/
  `GIT_WORK_TREE` and injected `GIT_CONFIG_*` — completing the `IsolatedEnv`
  sweep.** Two git call sites still ran with the ambient environment. Worse of the
  two: `scanner.ProbeIdentity` reads the caller's `user.name`/`user.email` to
  build the hard-fail identity-redaction matchers, so an injected
  `GIT_CONFIG_COUNT`/`GIT_CONFIG_KEY_*` (as a CI/agent sandbox can export) forged a
  fake identity and the caller's *real* name/email then sailed through the ship
  gate and the transcript sanitiser unredacted. It now runs with a new
  `gitutil.ScrubbedEnv` — the repo-selection and config-injection vars stripped but
  global config kept, since the caller's identity legitimately lives there and full
  isolation would blind the probe. `ahoy.runGit` (which derives the root-commit SHA
  and origin URL that key the cross-repo history registry) now uses the fully
  isolated `gitutil.IsolatedEnv`, so an inherited `GIT_DIR` can no longer register
  one repo's transcripts under another's immutable key.
- **The secret scanner detects a Google API key whose 35th character is `-`.** The
  `\bAIza…{35}\b` pattern is fixed-length and its class includes `-`, so a key
  ending in `-` had no shorter match to satisfy the trailing ASCII `\b` and the
  `hard_fail` secret slipped both the launch gate and the transcript sanitiser. The
  trailing `\b` is dropped (the `AIza` prefix and fixed length still bound it).
- **`home_path_self` redaction is case-insensitive.** The overlapping-secret and
  Unicode-boundary hunt added `(?i)` to the email/name/github identity matchers but
  left the caller's own home path case-sensitive, so on a case-folding filesystem a
  differently-cased spelling of `$HOME` — the same directory on disk — escaped the
  hard-fail `home_path_self` gate. It now folds case like its siblings.
- **Untrusted repo content is sanitised on every terminal render path, not just
  the lifeboat report.** The escape/C1 sanitiser that guarded `disembark`'s human
  report is now a shared `internal/termsafe` primitive, and the other render paths
  that printed repository-derived text raw — `abcd audit`, `docs lint`, `capture
  list` skip rows, the `intent`/`spec` boards, `memory` (bare + `ask`) — route
  through it. A crafted commit subject, file path, error string, or memory-page
  summary can no longer inject an ANSI escape to recolour or corrupt the report.
  The primitive also now masks the bidirectional-override and zero-width
  ("Trojan Source") classes, so untrusted text cannot visually reorder or hide
  characters so the rendered line differs from the bytes. JSON output is unaffected.
- **The identity pin is written atomically.** `identity.WritePin` persisted
  `.abcd/config/identity.json` with a plain in-place `os.WriteFile` — the fifth
  writer the iss-32 atomic-write consolidation missed (the guard flags only
  divergent atomic primitives, not a non-atomic one). It truncated the pin before
  rewriting, so a crash mid-write left a corrupt or empty gate config, and it
  followed a symlink at the path. It now routes through the canonical
  `fsutil.WriteFileAtomic` (temp + fchmod + fsync + rename + parent fsync).

- **The secret scanner now detects GitHub fine-grained PATs (`github_pat_…`) and
  PEM private-key headers.** Neither was in the bundled pattern set, so a
  current-generation GitHub token (GitHub's default since 2022) or a committed
  private key passed both the `abcd launch` ship gate and the history-transcript
  sanitiser unflagged.
- **Write-time transcript redaction no longer leaks raw secret bytes from
  overlapping matches.** `scanner.Redact` masked by longest-first substring
  replacement, so two partially-overlapping secret spans (e.g. an `sk-ant-` key
  running into a JWT) left the shorter token's tail verbatim, and the fail-closed
  re-scan could not catch the now-truncated remainder. Redaction is now by
  authoritative byte span (overlap bytes forced to `*`), matching the serializer.
- **History capture fails closed when the per-repo `pii.json` is broken.**
  `Scanner.ScanText`/`Redact` could not signal the degraded (`unavailable`) state
  the way `ScanBundle` does, so a malformed config silently redacted transcripts
  with a weakened pattern set and still reported success. A new `Unavailable()`
  accessor is now consulted before capture.
- **A per-repo config can no longer neuter a bundled detector by replacing its
  regex.** The severity floor clamped an override's severity but not its regex, so
  swapping a bundled pattern's regex for a never-match one disabled detection at
  full `hard_fail` severity. Bundled regexes are now immutable (a config may only
  raise severity / adjust label; new detection must use a new pattern name), and
  the config merge is all-or-nothing.
- **The launch bundle no longer ships denied namespaces or gitignored files
  reached through a symlink.** A symlink to (or into) the repo root let a
  dereferenced walk descend into `.git/**` and `.abcd/**`, and a symlink whose
  target was gitignored shipped the ignored content under the symlink's benign
  name. The structural deny is now re-applied to real paths at every level of a
  dereferenced walk, and the ignore probe covers the symlink target.
- **Command-error output no longer leaks a path equal to `$HOME` itself.** The
  redactor only rewrote paths *under* a root, so a message or `PathError` naming
  exactly the home directory slipped through — and its base segment is the
  username. `record-lint` likewise printed raw `*os.PathError` config-load paths;
  both now scrub the home/root prefix.
- **The launch bundle's gitignore exclusion fails closed on a git failure.** It
  delegated to a fail-open probe, so if git errored the exclusion pass admitted
  every gitignored file (typically `.env`-style secrets). A launch-local strict
  probe now distinguishes "nothing ignored" from a real git failure and rejects
  the affected candidates on failure; a plain non-git directory still resolves.
- **Git queries ignore inherited `GIT_DIR`/`GIT_WORK_TREE`/`GIT_INDEX_FILE` and
  config-injection env vars.** An inherited repo-selection variable could redirect
  abcd's isolated git queries at a different repository; those variables are now
  stripped before every invocation.
- **Transcript snippets no longer leak the head/tail of a short multi-byte
  identity value.** `sealLine` measured its fingerprint threshold in bytes while
  `maskSecret` used runes, so a short non-ASCII identity value kept visible
  characters; the two are now both rune-based.
- **`WriteFileAtomic` sets permissions on the open descriptor** (`fchmod`) rather
  than by name after close, closing a TOCTOU symlink-swap window; and
  `WriteFileAtomicPreserveMode` no longer silently widens an existing file to
  `0644` on a transient stat error (it fails closed).
- **The PII scanner detects real names, emails, and third-party home paths that
  RE2's ASCII `\b` was silently skipping.** A `hard_fail` `real_name` whose first
  or last character is non-ASCII (accented, CJK, Cyrillic) never matched — the
  name shipped unredacted; the `real_email`/`github_username` matchers were
  case-sensitive, so a case variant of the caller's own address slipped the gate;
  and `home_path_other` never fired at a realistic boundary (line start, after a
  space or `=`), so third-party home paths published verbatim. All three now use
  Unicode-aware, case-folding boundary predicates. Relatedly, a warn-level
  `home_path_other` span no longer suppresses a `hard_fail` `local_username`
  finding underneath it (which downgraded a username leak out of the ship gate).
- **The privacy-hygiene audit flags a bare home path with no trailing separator.**
  `absPathRe` required a path component *after* the username, so the leak itself —
  `HOME=/home/alice` at end of line — was never caught. The trailing separator is <!-- abcd-audit:allow -->
  now optional (matching the Windows branch).
- **The release-bundle gitignore probe ignores inherited `GIT_DIR`/`GIT_WORK_TREE`
  and config-injection env vars.** The strict probe appended to `os.Environ()`, so
  an inherited repo-selection variable could redirect it at a different repository
  and make a gitignored secret read as "not ignored" — promoting it into the
  release. It now runs with the same scrubbed environment as every other isolated
  git call (also applied to release-tag retention).
- **Terminal-report sanitisation strips the C1 control range (`0x80`–`0x9F`).**
  It masked C0 controls and DEL but let U+009B (CSI) through — an 8-bit terminal
  acts on it exactly like `ESC[`, reopening the escape-injection path from
  untrusted commit subjects/refs that masking `ESC` alone was meant to close.
- **The lifeboat pack overlap gate is case-insensitive on case-folding
  filesystems.** On macOS's default filesystem a differently-cased destination
  inside the source (`.../REPO/lifeboat` vs source `.../repo`) computed as an
  out-of-tree sibling and slipped the gate, so the pack wrote into the source
  tree.
- **The graveyard probe rejects option-like git refs from a hostile repo.** The
  lifeboat probe (whose stated threat model is hostile/archived repositories) fed
  branch names and an `origin/HEAD`-derived default branch straight to `git
  merge-base`/`branch`/`rev-list` as positional args; a crafted ref such as `-x`
  (written into `.git/refs`) parsed as a flag. Repo-derived refs beginning with
  `-` are now refused before reaching git — closing the argument-injection vector
  before a future richer subcommand makes it exploitable.
- **Memory-store reads are guarded against symlink and size attacks.** The sources
  registry (`.sources_index.json`) and each memory page were read with a bare
  `os.ReadFile` — no size cap, following symlinks — inside the repo working tree
  (a trust boundary) on every `abcd memory` verb, some under the store lock. A
  committed symlink to `/dev/zero` could OOM or hang the CLI. Both now route
  through a shared `fsutil.ReadGuarded` (`O_NOFOLLOW` + regular-file check on the
  open fd + byte cap).

### Fixed

- **`abcd install` no longer deletes a user's `.gitignore` content after an
  orphan `# BEGIN ABCD` fence.** An unbalanced BEGIN with no matching END made
  the rewriter drop every line to end-of-file, taking the user's own ignore rules
  with it. An unmatched BEGIN is now dropped alone; the content after it is
  preserved (mirroring the stray-END policy).
- **`git check-ignore` no longer inverts the answer for force-added files.**
  Dropping `--no-index` means a tracked file that matches a `.gitignore` pattern
  is correctly reported not-ignored, so the privacy audit stops flagging a
  force-added `DECISIONS.md` and the bundler stops dropping force-added files.
- **Recall keyword matching now handles inflected forms.** The stemmer could not
  round-trip e-drop (`merging`→`merge`) or doubled-consonant (`committing`→
  `commit`) inflections, and multi-word aliases bypassed stemming entirely, so
  guardrail domains like `COMMITTING` silently failed to match common phrasings.
- **Frontmatter and intent records agree on delimiter handling.** An unclosed
  frontmatter block is now treated as no-frontmatter (it previously harvested body
  prose as top-level fields), and the intent writer tolerates a trailing-space
  `---` delimiter exactly as the reader does.
- **YAML frontmatter flow-map keys are quoted.** A citation key containing a YAML
  metacharacter previously corrupted the record or broke the write→read round-trip.
- **Concurrent `abcd intent plan` runs mint distinct spec ids** (an exclusive
  advisory lock now guards the id-scan-and-write), and history capture attributes
  a byte-identical transcript from a distinct session to its own record instead of
  the first session's.
- **Several confident-but-wrong diagnostics are now guarded:** `abcd audit
  --root <missing>` and `disembark coverage <non-report>` return a usage error
  instead of fabricated findings; the privacy-hygiene rule surfaces an error
  rather than reporting clean when it cannot read the repo; brittle-reference
  linting skips fenced code blocks; and Cobra usage errors exit `2`, not `1`
  (which `abcd audit`'s tri-state reserves for "warnings only").
- **Robustness:** a malformed glob in the include config is a preflight error
  instead of a panic; an overflowing manifest pointer index is rejected instead
  of panicking; the intent identity gate compares the author git will actually
  stamp (honouring `GIT_AUTHOR_*`); inline-list items with quoted commas round-trip
  faithfully; and the lifeboat probe's tier gate matches what its adapters read.
- **The modular-rules loader resolves `.abcd/rules.json` from the repo root, not
  the current directory.** Run from any subdirectory, `abcd` looked up the
  per-repo overrides — and the kill switch — under the subdirectory, found
  nothing, and silently injected the default ruleset a repo had disabled. The
  loader now walks up to the nearest `.abcd` directory.
- **`abcd install` no longer rebuilds a malformed `.abcd/config.json` from
  scratch,** which destroyed whatever the user had. A JSON parse error is now
  respected: the file is left untouched and the install reports partial.
- **The issue-ledger reader rejects malformed records it used to accept
  silently:** a duplicate top-level (or nested) frontmatter key — where the reader
  kept the last value but a status transition rewrote the first — and a
  non-string `resolved_by` sub-value that validated clean then dropped to `""` on
  read.
- **The disembark voyage ledger logs SHA-256-format repositories.** Its root-SHA
  key accepted only a 40-char SHA-1; a 64-char SHA-256 root was rejected and the
  pack silently went unlogged.
- **The history transcript store accepts a SHA-256 root key too.** The same
  40-char-only assumption in `history.store`'s `rootSHARe` (a sibling of the voyage
  key above) made `history capture`/`list`/`read` all fail for a repo in git's
  SHA-256 object format — the ahoy layer derives the 64-char root SHA, but history
  refused it, so no session was ever stored. The key now accepts 40 or 64 hex.
- **Spec id minting cannot wrap to a negative id.** `specNum` discarded the
  `strconv.Atoi` overflow error, keeping the clamped `MaxInt64`, so an over-int64
  spec number made `NextID` compute `max+1` and mint `spc--9223372036854775808`. An
  unparseable/over-range number is now treated as no reservation.
- **Release-tag retention ignores prerelease/build tags.** `Tag()` renders the
  core `MAJOR.MINOR.PATCH` only, so a real tag `v1.2.3-rc1` surfaced in the plan
  as a phantom `v1.2.3` and collapsed against the real release; prerelease/build
  tags are now excluded (retention operates on release cores).
- **Distinct deleted paths key distinct graveyard findings.** The id cleaner
  *deleted* spaces and control characters, so two paths differing only in
  whitespace collided onto one finding id and one shadowed the other; the
  transform is now injective (percent-encoding), leaving ordinary paths unchanged.
- **The lifeboat pack destination gate treats an `ENOTDIR` stat as "absent"**
  (a prefix component being a file) rather than an uninterpretable error that
  refused a writable destination.
- **A relative PATH symlink is resolved against the symlink's own directory,**
  not the process working directory — so `abcd ahoy` no longer reports a bogus
  "foreign symlink" gap (and uninstall no longer refuses to remove a link it
  owns) for a correct relative install such as `/usr/local/bin/abcd ->
  ../lib/abcd/abcd` when run from another directory.
- **`source.classes` on a memory page is validated as a set, not an ordered
  list.** The same classes declared in a different order from their first
  appearance in `sources[]` were rejected, contradicting the schema's (and the
  error message's) set semantics.

### Changed

- **The coverage report is now schema v2.** Each brief section carries a `kind`
  (`extractable` — a source or a better adapter could ground it, so a blank is
  coverage debt — versus `human-owned` — a question only a person can answer, so a
  blank is not a failure), the durable form of the M2 cross-repo gate decision
  (adr-36). A blank additionally carries a `resolution` (`open`/`answered`/
  `deferred`) and, once answered, an authored `answer` whose provenance is a
  person and a date rather than a file it did not come from. `abcd disembark
  coverage` still refuses a report from a newer schema with an upgrade message.

### Added

- **`abcd intent "<text>"` files a new draft from quoted text — a symmetric
  create path.** Typing `abcd intent "I want users to feel X"` mints the next
  `itd-N` under the intent-store lock and writes
  `.abcd/development/intents/drafts/itd-N-<slug>.md`, seeded from the text with the
  canonical draft frontmatter and a minimal, lint-valid body skeleton — no `new`
  sub-verb required, mirroring `abcd capture "<text>"`. The old `abcd intent new
  "<text>"` still works as a backwards-compatible alias but prints a deprecation
  warning on stderr naming the quoted-text shape. Bare `abcd intent` stays
  read-only status + help and mutates nothing. Both ledgers' bare-form help now
  carry a one-line decision rule (nitpick/observation -> capture; user-facing
  change to ship -> intent). The `/abcd:capture promote` flow hands the issue text
  to this create path (itd-46).
- **`GL002` — a glossary-driven forbidden-synonym gate for the record lint.**
  The lint now reads each glossary term's `forbidden_synonyms` and flags an
  *enforced* synonym used as a standalone word in live prose, so terminology
  drift is caught by a detector instead of by eye (itd-43). Enforcement is a
  deliberate subset (`epic` first): most forbidden synonyms are common English
  words whose false-positive rate would sink the gate, and each enforced word
  must be one the glossary actually forbids. Matching uses explicit Unicode word
  boundaries — not the ASCII-only regexp `\b` — and skips code spans, YAML
  frontmatter, dated/historical records, and the glossary term files themselves.
- **Bare `abcd ahoy` now names the next step for the folder it classified.** An
  unmanaged git repo report points at `/abcd:ahoy install` as the way to adopt
  it, and a plain (non-git) folder report states there is nothing to act on —
  the read-only classification never mutates either (itd-40).
- **Synthesis over the record — `abcd disembark principles`, `press-release`,
  and `oracle`.** Three post-pack verbs interpret a packed lifeboat, each in
  one of two self-recorded modes. Without a payload they run **deterministic
  mode**: principles distilled evidence-only from the packed ADRs'
  Decision/Consequences bullets, the press release composed from the brief's
  own page (or the spine, or an honest placeholder), and the oracle scoring
  mechanically — a failed manifest verification is a `MAJOR_RETHINK` verdict,
  not an error; more blanks than grounded sections is `NEEDS_WORK`; a healthy,
  verified lifeboat ships `SHIP` — the first code home of abcd's registered
  review-verdict vocabulary. With `--*-json <file|->` they ingest a
  host-delegated agent's output behind the same trust guards as an intent
  verdict, under cite-or-be-dropped (a principle or oracle finding citing no
  live record id, graveyard finding, or packed path is dropped and reported; a
  press release citing nothing resolvable is refused whole). The binary stamps
  the oracle's attestation fields itself, so a model cannot fabricate a
  manifest hash. All synthesis artifacts live outside `manifest_sha256`, are
  fully replaced per run, and carry no wall-clock — the audit is keyed by the
  lifeboat's own manifest hash. The four agents (`principle-distiller`,
  `graveyard-interpreter`, `press-release-composer`, `lifeboat-oracle`) ship
  under `agents/` with itd-5's prompt discipline: versioned prompts in the 0.x
  calibration band, `reads_untrusted_input` declared, and an injection-canary
  fixture each (itd-88, adr-35).

- **`abcd embark` — a lifeboat comes ashore.** `embark probe <lifeboat> [target]`
  is the read-only reconciliation: it refuses a lifeboat whose provenance schema
  is newer than the binary (with an upgrade message), re-hashes every archived
  file against the pinned `manifest_sha256` so a tampered or truncated lifeboat
  is caught before anything is read in anger, and reports — in one bulk report,
  not a per-file barrage — every conflict with the target repository. `embark
  from <lifeboat> [target]` is the write path: it refuses entirely on any
  conflict (identical bytes are an idempotent skip, and a re-embark is a no-op),
  writes only the record families (ADRs, issues, intents, specs) through
  `os.Root` containment plus independent path validation — two layers, so a bug
  in one is not an escape — and never copies lifeboat prose into `CLAUDE.md`:
  it re-injects the *current* abcd marker block instead. The rendered result
  leads with the coverage report's blanks and their questions — the handoff to
  the human who must answer them. The packer now also carries the spec store
  (`rescue/specs/`), and every lifeboat's provenance records
  `record_manifest_sha256`, the seal over exactly the record-derived families
  that must survive a round-trip byte-for-byte: pack → embark → re-pack
  reproduces it, and embarking into a byte-copy of the source reproduces the
  full original manifest hash (itd-88, adr-35; closure re-scope in the
  2026-07-16 decision log).

- **The graveyard — what the project abandoned, in three strictly-ordered
  layers.** Every packed lifeboat now carries `graveyard/archaeology.json`
  (deterministic git archaeology: reverted commits, branches never merged into
  the default branch ranked by divergence age, paths deleted after substantial
  history, dependencies adopted then dropped, wholesale-rewrite commits — pure
  evidence, no interpretation, from any git repo) and `graveyard/abandoned.json`
  (what the record itself declared dead: superseded intents and ADRs, wontfix
  issues with their reasons, each ADR's Alternatives-Considered options, and
  rejected options named in the decision log). A new
  `abcd disembark graveyard <lifeboat-dir> --lessons-json <file|->` verb ingests
  a host-delegated interpretation over those two layers into
  `graveyard/lessons.json` under a **cite-or-be-dropped** validator: every
  lesson must cite live layer-1/2 evidence ids or it is dropped (reported, never
  fatal), low-confidence lessons are quarantined under
  `graveyard/low-confidence/` instead of the main file, and the untrusted
  payload is read behind the same trust guards as an intent verdict (size cap,
  no symlinks, unknown fields refused, schema version gated). Each ingest fully
  replaces the prior interpretation, so a promoted or later-dropped lesson
  leaves nothing stale behind. The validator — not the model's good intentions
  — is the difference between a graveyard and a séance (itd-88, adr-35).

- **`abcd disembark probe <repo>` — a read-only coverage probe over any
  repository.** It walks a repo without touching it and reports, per brief
  section, whether a lifeboat could ground it: `grounded` / `partial` / `blank`,
  with the tier it was grounded from, a confidence, and the evidence cited. A
  blank is a first-class result — it carries what abcd searched and the question
  a human must answer, so the report is a to-do list, not a shrug. Adapters
  degrade across three tiers — git (any repo), conventions (README, docs,
  CHANGELOG, manifests, ADRs wherever they live), and abcd-native (`.abcd/`) — so
  a richer repo grounds more, and the `graveyard` section grounds from git
  history alone (reverts, deleted files, dependency churn). Every read is
  contained to the repo (`os.Root`), bounded, and non-blocking, and the source
  tree is byte-identical afterwards — the probe never writes to a source. A
  companion `abcd disembark coverage <report.json>...` reduces several probe
  reports to one section×repo table with an always-blank verdict per section:
  the delta between a record-rich repo and a git-only one is what keeping a
  record is worth, legible as a number. Both are read-only operator verbs (no
  `/abcd:disembark` command surface yet); the packer that writes a lifeboat is a
  later milestone (itd-88, adr-35). The dependency-manifest detector spans Go,
  Node, Rust, Python (pip/poetry/pdm/uv/pipenv), Ruby, and PHP, so a real project
  is not reported as having no dependencies merely because the probe did not know
  its packaging tool (found probing a Python/uv repo in the M2 cross-repo run).

- **`abcd disembark plan <repo>` — a dry run of the packer.** It shows the
  complete file set a lifeboat pack would write — brief citation maps for the
  grounded sections, `coverage.json`/`coverage.md`, verbatim copies of the ADRs
  and the issue ledger, the rescue spine (the intent corpus where one exists, a
  git-derived summary where it does not), and a `_provenance.json` carrying a
  pinned `manifest_sha256` over every other file — and writes **nothing**. Plan
  and the eventual packer are one code path, so the dry run cannot describe a pack
  a real pack would not perform; a re-plan of an unchanged source is byte-for-byte
  identical (the manifest carries no timestamp). `--json` emits the manifest
  (paths, sizes, and the hash — never file content). Still a read-only operator
  verb (no `/abcd:disembark` command surface yet); the destination write path is
  a later milestone (itd-88, adr-35).

- **`abcd disembark pack <repo> <dest>` — writes a lifeboat out-of-tree, and the
  `/abcd:disembark` command surface.** It writes the planned file set to `<dest>`
  and never to the source (a test hashes the source tree before and after).
  Everything that stops a pack destroying real work is enforced: a **destination
  safety gate** refuses unless `<dest>` is absent, an empty directory, or an
  existing lifeboat abcd produced (it carries a parseable `_provenance.json`) —
  and refuses a symlinked destination, one inside a `.git/` directory, or one that
  overlaps the source tree. The planned bytes are **secret-scanned before any
  write** and a hard-fail refuses the whole pack — a secret is fixed at source,
  never redacted into the artefact. Files are written into a staging directory
  through `os.Root` (no crafted path or symlink escapes it) and renamed into
  place, so a crash leaves staging, never a half-lifeboat; `_provenance.json` is
  written last. Any abcd marker block in a copied record is stripped so embarking
  the lifeboat cannot plant a stale rules-loader. Each pack appends one line to an
  append-only voyage ledger at `~/.abcd/voyage/<source-root-sha>/disembark/history.jsonl`,
  keyed on the source's root-commit SHA and carrying the manifest hash. `--json`
  emits the result (destination, file/byte counts, hash, voyage status).

- **Session transcripts are captured automatically when a session ends.** A
  `SessionEnd` hook now runs `abcd hook session-end`, which redacts the session
  transcript through the existing two-stage, fail-closed scanner and files it in
  the local per-repo store — no flag to pass, no command to type. `abcd history
  list` shows the records. It is wired to `SessionEnd` (which fires once when a
  session terminates) rather than `Stop` (which fires once per assistant turn) —
  the transcript grows through a session, so a `Stop`-wired capture would store a
  fresh, larger superset every turn. The store has existed since the native transcript
  corpus landed (adr-29) and was **called by nothing**: `history.Capture` was
  built, correct, and unused, so no session was ever stored. That gap was the one
  cost on the board that could not be recovered later — a session that ends
  without being captured cannot be reconstructed by any amount of future work.
  The hook is operator-internal, never blocks the host, and always exits `0`: a
  malformed payload, a missing or non-regular `transcript_path`, a hostile
  session id, or a directory that is not a git repo each capture nothing, say why
  on stderr, and exit cleanly — a `Stop` hook that errors or hangs would wedge
  the session, which is strictly worse than a missed transcript. Re-capture is
  idempotent (a `Stop` hook may fire more than once per session), the transcript
  open is non-blocking so a FIFO cannot hang the hook, and nothing is ever
  written to stdout. It needed a new verb because `history capture` cannot be
  wired to a `Stop` hook: from stdin it *requires* `--session <id>`, and a `Stop`
  hook delivers its session id inside a JSON payload (itd-89, adr-29).

- **A session that starts in a repo where abcd is not installed now says so.** A
  `SessionStart` hook runs `abcd hook session-start`, which — when the current
  repo is a git repository whose transcript store has not been bootstrapped —
  prints a one-line notice telling the user their sessions will not be captured
  and how to fix it (`abcd ahoy install`). Without it the automatic-capture hook
  above fails silently: the plugin is enabled, the user assumes their transcript
  corpus is accruing, and it is not. The notice rides `SessionStart`'s visible
  channel (stderr on a non-zero exit) and never blocks the session; every case
  that is *not* a bootstrappable-store problem — a non-git cwd, a malformed or
  empty payload, an already-installed store — stays completely silent and exits
  `0` (iss-95, itd-89).

- **`abcd audit` — a read-only repo-conformance check.** One command reports
  whether a repository follows the working conventions: the three-tier `.abcd/`
  layout, an `AGENTS.md` router, decisions durable in a committed
  `.abcd/work/DECISIONS.md`, docs currency (reusing the docs-lint engine where
  `docs/` exists), and privacy hygiene (no absolute local paths in committed
  files, waivable per line with `abcd-audit:allow`). It runs against any repo
  given only a working directory, prints a grouped human report with a fix per
  gap or machine JSON (`--json`, stable rule ids, `{ "findings": [] }` when
  clean), and exits with a tri-state code — `0` clean, `1` warnings only, `2`
  any error — so it gates CI as well as onboarding. It answers a different
  question from `abcd ahoy doctor`: `doctor` is tool-setup health, `audit` is
  repo conformance. `/abcd:prepare-this-repo` now runs `abcd audit` for its
  Phase 2 gap report instead of hand-auditing (iss-86).

### Fixed

- **`--json` and stderr command errors no longer leak the developer's home or
  working-directory paths.** `cli.Run` routes every command error through the
  machine envelope, so identity-bearing paths reached it three ways: an
  `os.PathError`/`os.LinkError` (e.g. `memory ask --page-json` on a missing file),
  a path `fmt`-formatted into a core error (e.g. `capture` on a symlinked ledger
  dir), and a custom error type (e.g. history's home-rooted store path). The
  `Run()` boundary now redacts the working-directory and home roots (to `.` and
  `~`) and reduces any remaining `PathError`/`LinkError` path to its base name.
  Generalises the per-branch fix made in `iss-29` (iss-76). A verb echoing a
  user-supplied absolute path outside both roots is out of scope, tracked in
  `iss-81`.
- The `intent_lifecycle` record-lint rule now **blocks duplicate intent ids**.
  Id allocators are branch-local — parallel agents on separate branches each
  scan for `max + 1` and mint the same id — so two intents both claimed
  `itd-82` and both merged with every gate green. The rule flags *every* file in
  a colliding set, not just one: the linter cannot know which claimant is
  authoritative, and flagging a single file would imply the others are fine. The
  collision itself is resolved (the later claimant renumbered to `itd-83`); the
  underlying minting scheme is tracked as `iss-80`.
- `memory ingest --keep-original` writes the stored source copy through the
  canonical `fsutil.WriteFileAtomic` (temp + fsync + **chmod + parent-directory
  fsync**) instead of an inline temp+rename that omitted both — the fifth
  divergent atomic write the `iss-32` consolidation left untouched. The
  one-canonical-primitive detector now also flags inline `os.O_EXCL`+`os.Rename`
  sequences, not just named primitives (iss-79).

### Added

- **Four reviewer agents ship with the plugin**: `abcd:ruthless-reviewer`
  (correctness, resource handling, error paths, dead code),
  `abcd:security-reviewer` (adversarial review of a trust boundary),
  `abcd:docs-currency-reviewer` (every user-facing claim verified against the
  code), and `abcd:sota-researcher` (evidence-tiered state-of-the-art research).
  Every repo with the abcd plugin enabled gets the same review bar, versioned in
  the repo rather than in a per-machine harness config. Each renders a binary
  verdict, and every finding it emits must carry a concrete failure scenario —
  the LLM-judge calibration discipline (itd-81).
- **Intent-fidelity review** (itd-80): the ship move now emits a report-only
  fidelity-review receipt, and `abcd intent review ingest --verdict-json <path>`
  applies the host-produced verdict back onto the record. When `abcd spec close`
  ships a linked intent (`planned/ → shipped/`), it parks a deterministic OWED
  receipt marker in the intent's `## Audit Notes` and writes an ephemeral review
  request under `.abcd/.work.local/reviews/` (gitignored); the emit is
  non-fatal, so a failure never un-ships the intent. `abcd intent review ingest`
  validates an untrusted intent-fidelity verdict JSON fail-closed (schema,
  in-enum verdicts, cited evidence, and each `criterion_id` bound to an actual
  Acceptance-Criteria bullet), then either replaces the OWED stub with the
  rendered per-criterion verdicts and honoured/diverged/missing audit
  (`INGESTED`, idempotent — a re-ingest is a no-op) or quarantines a bad payload
  (`DEAD_LETTER`: all criteria `INCONCLUSIVE`, raw payload retained) — never a
  partial application. Bare `abcd intent review <itd-N>` re-emits a shipped
  intent's request. The single source of truth is the intent file's Audit Notes;
  there is no side receipt store.

- The **intent lifecycle** verbs `abcd intent` and `abcd spec` (itd-80), the
  front doors onto the native intent store (`internal/core/intent`). Bare
  `abcd intent` renders a read-only lifecycle summary (intent counts by bucket,
  spec counts by status, and the linked intent↔spec pairs); `abcd intent plan
  <itd-N>` mints a native spec for a draft intent that carries a non-empty
  `## Acceptance Criteria` section (the itd-1 gate), writes both sides of the
  bidirectional link (the spec's `intent: itd-N` and the intent's
  `spec_id: spc-N` plus a default `kind: standalone`), and moves the intent
  `drafts/ → planned/` — fail-closed, so every intermediate on-disk state stays
  valid under the `intent_lifecycle` record-lint rule. `abcd intent link <itd-N>
  <spc-N>` retroactively links a planned intent to an existing spec, refusing a
  spec that realises a different intent. Bare `abcd spec` renders the spec-store
  status; `abcd spec close <spc-N>` moves a spec `open/ → closed/` (the
  lifecycle reconcile that trails a close lands in a later phase). The
  frontmatter line-scanner shared by these stores now lives in
  `internal/core/frontmatter`.
- The **modular rules loader** core and its `abcd rules [domain]` verb (itd-3,
  phases 1 + 3). `internal/core/rules` holds binary-bundled default rule domains
  (COMMITTING, DOCUMENTATION, ROADMAP, ISSUES, INTENTS, LIFEBOAT, PII, and
  OPINIONS — whose rules point at the canonical conventions under
  `.abcd/development/principles/` rather than copying them) merged
  with an optional per-repo `.abcd/rules.json` override (per-field domain
  override, sticky kill switch), with word-bounded recall matching (including a
  conservative suffix stemmer so `commits`/`issues` recall their keyword),
  `*<DOMAIN>` star-commands, and per-domain dedup signatures. Bare `abcd rules` renders the
  active rule set; a positional `DOMAIN` (case-insensitive) scopes to one; a
  malformed `rules.json` fails closed. A Claude Code prompt-router hook
  (`abcd hook prompt-router` / `prompt-router-reset`, operator-internal) injects
  the matched rules just-in-time on `UserPromptSubmit` with per-session
  signature dedup, clears the ledger on a `SessionStart`/`PreCompact` reset
  (event-driven refresh; a large fixed-N counter is only a backstop), and is
  fail-closed and non-blocking — a malformed payload, unreadable `rules.json`,
  or state error injects nothing and logs out-of-band, never wedging a session.
  The `hooks/hooks.json` manifest wiring lands with ahoy in the next phase.
- A `surface_coverage` record-lint rule (iss-35): the deterministic half of the
  brief↔surface cross-check. It reads the plugin surface
  (`rules.surface_coverage.commands_dir`, `skills_dir` — outside the lint roots)
  and the brief's surface registry table (`rules.surface_coverage.registry`, by
  convention `.abcd/development/brief/04-surfaces/README.md`), and asserts three
  invariants: every real surface has a registry row; every row marked `shipped`
  in the registry's **Status** column has a backing surface while every `staged`
  row (a design target) has none; and every row's status is `shipped` or
  `staged`. The bare `/abcd` top-level is binary-backed and exempt from the file
  check. Chapter-link resolution stays with `links_resolve`; the semantic half —
  each row's prose vs. binary behaviour — stays a release-gate agent check.
- A managed-repo **git-identity gate** (iss-62): a repo can pin its expected
  commit identity in `.abcd/config/identity.json`, and every commit is checked
  against it. `ahoy doctor` reports a divergence (a repo-local override that
  differs from the pin, or an unset identity) or an un-pinned repo; `ahoy
  install` adopts the gate by pinning the current git identity; `ahoy
  identity-check` exits non-zero on a mismatch; and the `pre-commit` hook
  fail-closes so a stray identity (e.g. a sandbox default) is caught at commit
  time rather than discovered later. A repo with no pin is unaffected.
- A `context_status_free` record-lint rule: the shared orientation file
  (`rules.context_status_free.target`, by convention `.abcd/work/CONTEXT.md`)
  must carry no phase/status claims — status is read live from the CLI and
  the ledger, never hand-written into orientation docs. Patterns are
  configurable (`rules.context_status_free.patterns`) with sensible defaults;
  lines matching inside fenced code blocks are skipped.

- A `/abcd:prepare-this-repo` command — audits the current repository against
  the abcd record and adopts the three-tier `.abcd/` layout, a marked
  working-conventions section in `AGENTS.md`, and the commit gates; an interim
  bridge until repos are managed directly. Owned repos only (it refuses
  elsewhere), and it migrates the older root-level `.work/` scaffold layout
  with explicit sign-off.
- `/abcd:consult` and `/abcd:ingest` commands — consult the user-level sources
  corpus (confidential entries are never cited or named in public artifacts)
  and ingest a URL or document into it with extracted reference metadata,
  keywords, and a text-quality check. Both are thin fronts on the corpus's own
  tooling and stop gracefully when no corpus exists.
- A `persona_registry` record-lint rule: press-release quote attributions
  (`said <Name>,`) must name a persona from the registry file the rule's
  `registry` key points at; unknown names are blocker findings. Configured
  per repo in `record-lint.json`; the historical record is skipped via the
  standard content-drift exemptions.
- `abcd capture --blocked-by <iss-N,…>` records typed dependency edges on a new
  issue, and `capture list` / the status board now render a derived-priority
  view: unblocked issues first, then by severity, with blocked rows annotated
  `[blocked-by iss-N,…]`. There is no stored priority — the ordering is a
  read-time projection, so resolving a blocker re-prioritises its dependents
  automatically.
- A store-contract README for the issue ledger (`.abcd/work/issues/README.md`).

### Changed

- `abcd intent plan` seeds a new native spec with a clear author-guidance
  placeholder in its `## Summary`, rather than a bare `TODO` (iss-68).
- `abcd spec close <spc-N>` now reconciles the linked intent (itd-80): it moves
  the intent `planned/ → shipped/` and then closes the spec, so one command
  completes the lifecycle transition. It is fail-closed (a missing/empty intent
  link, a non-existent or ambiguously-linked intent, bidirectional drift, or an
  intent in an unexpected bucket refuses with no partial move) and idempotent (a
  re-run on an already-shipped intent / already-closed spec is a clean no-op).
  The intent's `## Audit Notes` are left untouched. A new `spec_lifecycle`
  record-lint rule mirrors `intent_lifecycle` on the spec side: every spec under
  `specs/{open,closed}/` must carry a well-formed `id`/`slug`/`intent` link whose
  named intent EXISTS and points back at this spec (bidirectional agreement).
- The issue ledger moved from `.abcd/development/activity/issues` to
  `.abcd/work/issues` (the committed shared-working tier).
- The atomic-write and real-directory primitives are consolidated onto
  `internal/fsutil` (iss-32): the ahoy, capture, and memory store writers no
  longer keep their own divergent temp-file+rename copies. Two observable
  effects of routing through the canonical primitive: the ahoy and capture
  writers now fsync the parent directory after the rename (a crash-durability
  strengthening they previously lacked), and memory pages are written at a
  fixed `0644` (an explicit chmod, where the old writer left the mode subject to
  the process umask). A `TestNoNonCanonicalAtomicWritePrimitives` guard keeps a
  fifth copy from reappearing.

### Removed

- The `created` and `updated` frontmatter fields on issues. Git is the canonical
  source of an issue's timeline; the ledger no longer duplicates it.

### Fixed

- **Launch dogfood gate — identity false positive and resolver race** (iss-31).
  The secret/PII scanner no longer hard-fails on a system path such as
  `/dev/null` when the machine username collides with a system directory name
  (e.g. a user called `dev`): a local-username match is suppressed only when it
  is the top segment of an absolute system path, so genuine username leaks
  (nested under a home root, or bare) are still caught. The launch bundle's
  compiled-glob cache is now guarded by a mutex, removing a data race when the
  transport-agnostic core resolves bundles concurrently.
- **Memory-ingest boundary — partial-failure reporting and CRLF parity**
  (iss-30, continued). When `abcd memory ingest --keep-original` fails to store
  the original *after* the pages and registry are durably written, it no longer
  reports total failure: the successful ingest is reported (pages listed) with a
  warning and a non-zero exit, and the failure message names only the
  repo-relative store location — no absolute path, in text or `--json`. CRLF
  documents now split identically to their LF form (`splitFileFrontmatter`
  normalises line endings like its sibling parsers), so a `\r\n` closing `---`
  delimiter is no longer rejected and hashes/summaries no longer silently
  degrade.
- **Fail-closed capture surface** (iss-29). A mistyped `capture` subcommand
  (e.g. `abcd capture resovle iss-1 …`) is no longer swallowed as free text and
  filed as a new issue; it is refused with a did-you-mean and writes nothing.
  Errors requested with `--json` are now emitted as a `{"error": …}` envelope
  rather than raw Go text, and `abcd docs lint` with a missing or unreadable
  config reports a clean, repo-relative diagnostic instead of a raw file error
  that leaked the absolute config path.
- `abcd` status now reports `IsGitRepo` correctly in a linked git worktree or a
  submodule, where `.git` is a regular gitfile rather than a directory (iss-72).
- `abcd intent plan` now refuses an `## Acceptance Criteria` section with no
  top-level `-`/`*` bullet, matching the ingest gate — an intent can no longer be
  planned into a state where every fidelity verdict dead-letters for having zero
  positional criteria. The intent template's Audit Notes placeholder is cleared
  when the first review block lands, so a populated audit carries no stale "Empty"
  claim (iss-67).
- The frontmatter scanner (`internal/core/frontmatter`, used by `abcd intent`/
  `spec` and record-lint) now tolerates a trailing space or tab on the `---`
  delimiters; previously a `--- ` closing delimiter went unrecognised and every
  body line after it was misread as a frontmatter field. `record-lint` no longer
  keeps a divergent copy of the scanner — it routes through the canonical one and
  inherits this fix (iss-69).

### Security

- **Memory-ingest fetch/read hardening** (iss-30). `abcd memory ingest` now treats
  a non-2xx HTTP response as an error instead of storing the 404/500 error page as
  source content; the SSRF guard additionally rejects NAT64 (`64:ff9b::/96`) and
  6to4 (`2002::/16`) IPv6 addresses that embed a metadata/loopback/private IPv4; a
  local source file is size-capped like the URL path; and a `~user` path is left
  literal rather than being mangled into `home`+`user`.
- **Spec-store hardening** (iss-68). The spec-store reader now opens a file once
  with `O_NOFOLLOW`+`O_NONBLOCK` and validates the file descriptor before reading,
  closing a symlink-swap window (and never blocking on a FIFO leaf). `NextID` fails
  closed on an intent `spec_id` that carries no parseable reservation number (e.g.
  `spc-` with no digits) instead of silently dropping it from the id-reservation
  scan (which could hand out a colliding id); a `spc-N` or `spc-N-<slug>` form still
  reserves N, consistent with record-lint. (The leaf-only ancestor-symlink guard
  and the atomic-rename clobber check are documented as accepted under the
  trusted-worktree model.)
- **Release receipt-gate hardening** (iss-70). The `receipt_gate` record-lint
  rule now binds each semantic-pass receipt to the gate it attests: a receipt
  satisfies a required gate only when its `policy.detector` equals that gate name,
  not merely when a `<gate>.json` file exists. This closes a hole where one
  genuine PROMOTE receipt copied across every gate's path satisfied them all.
  Arming (`record-lint --release-gate`) now treats the caller's required-gate list
  as authoritative even when empty — an argless arming clears the gates and fails
  closed rather than inheriting the committer-editable in-tree list. The
  `gate_lockstep` workflow parser no longer mistakes a nested `with: name:` for a
  step name. (The receipt-gate remains disabled outside release time.)
- **Secret-scanner serialisation hardening** (iss-65). A serialized scan finding's
  snippet now masks *every* secret on its source line, not only the finding's own
  token — two secrets sharing a line (a minified `.env`, collapsed JSON) no longer
  leak each other into the `abcd launch --json` report. The content sniff no longer
  misclassifies a valid UTF-8 file as binary when a multibyte rune straddles the
  8 KB boundary (which would have skipped scanning it), and a bundle file that
  cannot be read is now surfaced in `unscanned` rather than silently dropped.
- **Issue-ledger transition hardening** (iss-71). `abcd capture resolve`/`wontfix`
  now run their find→move under the same ledger lock id allocation uses, so two
  concurrent conflicting transitions on one issue can no longer land it in two
  status directories at once. A migrator-supplied `ForceID` is validated against
  the `iss-N` shape before any path is built, so a traversal id cannot touch the
  filesystem outside the ledger.
- **Rules-loader trust hardening** (iss-66). The per-repo `.abcd/rules.json` is now
  opened once with `O_NOFOLLOW` and validated on that file descriptor, closing a
  Lstat-then-read window where the file could be swapped for a symlink. The
  prompt-router's per-session dedup state moved off the world-writable shared temp
  dir to the per-user cache dir (`ABCD_RULES_STATE_DIR` still overrides), so a local
  co-tenant can no longer pre-create the predictable state path to suppress rule
  injection.

## [v0.1.0] - 2026-07-07

First tagged milestone: the Go rebuild through Phase 2. abcd is a single,
host-agnostic Go binary that is also a plugin for compatible agent harnesses, holding all
behaviour in a transport-agnostic `internal/core` behind a Cobra CLI front door and
a markdown plugin surface that shells out to it.

### Added

- Phase 0 scaffold: Go module (`github.com/<personal account>/abcd-cli`), a
  transport-agnostic `internal/core`, a Cobra CLI front door (`abcd` status
  board and `abcd version`), the plugin surface, and the design record carried
  forward as the build specification.
- Phase 1 — install and launch. `abcd ahoy` installs abcd into a repo
  (folder-kind detection, visibility-driven gitignore, idempotent marker blocks in
  CLAUDE.md/AGENTS.md). `abcd launch --dry-run` renders a curated release bundle
  that excludes `.abcd/**` by default-deny, running a native secret + PII scanner,
  strict SemVer, marketplace-lockstep anti-drift, and newest-per-line retention over
  the bundle.
- Phase 2 — native capture substrates. `abcd history` is a SHA-keyed, redacted,
  gitignored transcript store (`list`, `show`, and a fail-closed `capture` write
  path); `abcd capture` is a directory-as-status issue ledger; `abcd memory`
  provides deterministic ingest / ask / lint.
- `abcd docs lint` — a deterministic docs-currency gate over `docs/` and the repo
  root: change-narration in a doc body, a broken relative link, or a stray
  top-level markdown file each fails the gate.
- `record-lint` — a deterministic drift gate for the `.abcd/development` design
  record (banned tokens, git-metadata, link resolution, intent lifecycle), wired
  blocking into CI and the pre-push preflight.
- Derived-versioning design record (intent itd-73 + ADR-31): the release version
  is derived from intents' declared impact, never hand-authored. The derivation
  itself lands in a later phase.
