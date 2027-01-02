---
id: itd-2612090324132384
slug: a-team-that-works-in-codex-can-have-abcd
spec_id: spc-2612300146386688
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609201916056194]
related_intents: [itd-2612261148287517, itd-2612261148296589, itd-2612241131523235, itd-2612081252093459, itd-2612100728152309, itd-2612100707088457, itd-2612161234177016, itd-2612092118041024, itd-2611011230226453, itd-2610161621364075, itd-2612131636505927, itd-2611190107385638]
related_adrs: [adr-2612100728177286, adr-2612100728170293, adr-2612081326465073]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# Codex reviews a change on the person's own ChatGPT sign-in

## Press Release

> Someone who pays for ChatGPT can now have Codex review a change before it lands, on that subscription and with no API key. They sign Codex in once, into a profile abcd keeps for it, and name in their own settings the model and the repositories it may review. `abcd land review codex` sends Codex the change, meaning its commit messages, its diff and the files it touches, after the same checks a connected provider gets, and writes the verdict as a review return, which can stand as the code review or as the security review of a landing. A build can give either of those two reviews to Codex the same way. Where Codex declines to review, abcd says that it declined and counts nothing. Until Claude, Gemini and Codex have been run side by side on a few real changes, the two Claude reviews are the ones that count. Unless the person asks otherwise, Codex is handed nothing else of the repository: it starts in an empty folder, inside its own sandbox, unable to write and with no network for its commands. For one review asked by hand the person may also let it read the project with the change in it, and may name the model and the reasoning effort. It then gets what a Claude reviewer of the same role gets: one page of instructions, one folder holding the project with the change, and one shape of answer. That folder can also be written once, with `abcd land review folder`, and handed to several reviewers. No unscreened text of the change is in it. Its other files are those of a version a branch of origin already holds; they are not screened, and abcd does not ask whether origin is public, so a private origin passes: the person's own list of repositories is what lets Codex read one. The return says that abcd's guard did not watch what Codex ran, and what reached OpenAI. It works on the person's own Mac and on no server.

## Why This Matters

> A person who wants a second model family to review what Claude built, and who already pays for ChatGPT, has no way to use that subscription in abcd. Each review that moves off Claude also leaves more of the Claude allowance for building. The runners abcd ships are claude and opencode (`internal/core/runner/runner.go`), and admission asks for a provider block that lists a route's model, the one exception being the walled claude runner on its own vendor (`admitModelFor`, `internal/core/runner/config.go`). `abcd land review` sends a change to a connected provider and writes a return the landing gate reads (`internal/core/landreview`), but a ChatGPT sign-in is no provider block. So a person's Codex plan buys nothing inside abcd today.
>
> On 16 December the person set the direction (dcn-2612161407004227): a sign-in and not a key, and a read-only Codex reviewer held by Codex's own sandbox as the first usable step. The order in force is that of dcn-2612261027286072, which puts reviews first. On 26 December the product thinker let Codex review abcd's own repository (dcn-2612261148211457) and put the reviewer first and alone (dcn-2612261148215394). On 29 December the product thinker ruled that Gemini, Codex and Claude can each be chosen for both reviews of a change, the code review and the security review, with the three compared side by side on a few real changes before any but Claude's two counts. <!-- record-lint: forward-looking -->

## Mechanism

We expect a Codex review of the change alone to do as either of a landing's two reviews because `abcd land review` already records verdicts from models that see only what they are sent, and `codex exec` runs headless on the saved sign-in of the `CODEX_HOME` it is given, reads its prompt from standard input, writes its final message to a named file and reports token counts, as OpenAI documents and codex-rs at tag `rust-v0.180.0` shows. This would be shown wrong if a launch wrote anything, read a file its permission profile does not grant, the profile's sign-in file among them, contacted a host other than OpenAI's model and sign-in services or left the profile signed out; if more than one answer in five over the first twenty reviews could not be used as a return; or if most of its blocking findings proved to be about code it had not been sent. For the security review there is evidence against it already: in an experiment of 36 runs, Codex declined all 18 security reviews asked of it with instructions another vendor's model accepted. The security review may still be given to Codex, and a declined one counts for nothing.

## Scope Conditions

- A Codex version with a committed passing probe log for that exact version, compiled into abcd; any other version is refused, naming the probe command (adr-2612081326465073 decision 3, by reference). <!-- cond: cond-2612300146385282 -->
- The person's own Mac, where Codex's sandbox is Seatbelt. Linux and every server or CI runner are outside this record (dcn-2612261148211457). abcd refuses another system and a marked CI run; that the Mac is no server is otherwise the person's to keep. <!-- cond: cond-2612300146384120 -->
- The sign-in route only: a ChatGPT sign-in the person made once into an abcd profile of kind codex, stored as a file inside it, one launch at a time; abcd never reads, copies or forwards it, and one person's sign-in serves only that person's own machine (dcn-2612161407221244, dcn-2612161407263728). <!-- cond: cond-2612300146380392 -->
- Repositories: a public one only where the person's own settings name it (dcn-2612261148221704), and a private one as dcn-2612241155236475 has it. <!-- cond: cond-2612300146385759 -->
- The code review and the security review of a change, whichever the person or a lane gives Codex, outside the drive; no other role (dcn-2612261207458144, as corrected on 2026-12-30). <!-- cond: cond-2612300146385161 -->
- Codex is sent the change and is not given the repository (dcn-2612261148388740), save that a review asked by hand may also be given the project folder: the tree of the change's base where origin holds it, with the files the change touches laid over it as cleared (dcn-2701011319017054, dcn-2701011446535223); a role that writes, or a reviewer that opens the lane or the head's checkout, is itd-2612261148287517. <!-- cond: cond-2612300146389189 -->
- A change whose review material fits the limits `abcd land review` already holds, every touched file sendable as text. <!-- cond: cond-2612300146381284 -->
- A computer whose Codex settings an administrator manages, and a sign-in whose plan sends managed settings, are turned away (dcn-2612161513494061, dcn-2612261148233738). <!-- cond: cond-2612300146387138 -->
- adr-2612100728177286, adr-2612100728170293 and adr-2612081326465073 are accepted, and nothing here rests on a proposed ADR. <!-- cond: cond-2612300146387574 -->
- Proof runs against a fake codex that records its argv, environment and input, a rendered profile and a stream shaped on the documented events, except what only Codex itself shows: the items of Step 0, run by a committed probe script per version; `codex sandbox macos` needs no account for the sandbox probes, but the live `codex exec` run, on a profile rendered from the same baseline as a review's, is what admits a version. <!-- cond: cond-2612300146382191 -->

## Acceptance Criteria

Proposed by the technical facilitator and not yet confirmed by the person. Rewritten on 2026-12-26 from the criteria of 16 and 24 December for a reviewer alone (dcn-2612261148215394, dcn-2612261148388740); the builder's, and those of a reviewer that opens the repository, moved whole to itd-2612261148287517, and the plugin's to itd-2612261148296589. Revised on 2026-12-30 by the technical facilitator on auto for the product thinker's ruling of 29 December that either review may be Codex's: the fourth, the twenty-sixth, the twenty-seventh and the last. Revised on 2027-01-01 for the product thinker's ruling that Codex may read the whole project, and for the technical facilitator's test of which version of it (dcn-2701011319017054): the first, the criteria on the launch folder, the baseline and what a return states, and the four added at the end. Revised on 2027-01-01 by the technical facilitator on auto for the product thinker's ruling that one review page serves all three models (dcn-2701011446535223): the two criteria on `--project`, and the one added after them for the folder.

- **Given** `runner.codex` enabled in the person's layer with a profile of kind codex the person signed in to once and a model, and an admitted repository, **when** `abcd land review codex` runs on a committed branch and the run names no effort and no model, **then** a fake codex receives exactly `exec --json --ephemeral --strict-config --ignore-rules -C <launch folder> -o <abcd's file> -m <model> -`, with no `--sandbox` flag, no `--add-dir` and no `-c` value, the instructions and the change on standard input, and an environment of exactly `PATH`, `HOME` set to an empty folder made for that launch, `CODEX_HOME` set to the profile, `CODEX_SQLITE_HOME` set to a folder made for that launch outside the profile, `TZ` set to `UTC`, and the locale.
- **Given** a change, **when** its material is gathered for codex, **then** it is what a provider block would be sent, cleared by the same scanner, and every refusal `abcd land review` makes before or instead of sending to a provider applies, with nothing handed to codex.
- **Given** an answer that passes the check a provider's answer passes and has what the criterion on a completed turn asks, **when** the launch ends, **then** the return is written as a provider's is, its first line naming the head in full, its header naming the codex runner and the model asked for and no model reported, with the token counts of `turn.completed`; and **when** it is given to `abcd land --record-review` with a passing agent's return, **then** it counts as one of the two.
- **Given** a pair holding a codex return, **when** `abcd land --record-review` reads it, **then** it is judged as any pair is: the codex return may stand as the code review or as the security review, two returns whose headers name one model are refused as one reviewer, and abcd claims nothing about which return judged what. Its one rule for a Codex return alone is that a return whose header says that none of the paths the change touches were spoken of is refused. Until Claude, Gemini and Codex have been run side by side on a few real changes, the two Claude reviews are the ones that count (the product thinker's ruling of 29 December 2026); that is the session's duty, which abcd cannot check.
- **Given** an empty final message, a failed or cut-short turn, no `### Verdict` section or a verdict naming another commit, **when** the launch ends, **then** no return is written, what was answered is kept as unusable, and the reason is named.
- **Given** `OPENAI_API_KEY`, `CODEX_API_KEY` or `CODEX_ACCESS_TOKEN` set in abcd's environment, **when** a launch starts, **then** codex's environment holds none of them, nor any variable outside the list of the first criterion.
- **Given** any configuration, route or flag, **when** abcd launches codex, **then** none of `--dangerously-bypass-approvals-and-sandbox`, `--dangerously-bypass-hook-trust`, `--approve-for-me`, `danger-full-access`, an `approvals_reviewer` value, or `--trust` on a version that has it, appears in its argv or in the configuration abcd wrote.
- **Given** `runner.codex`, its model, its profile or its list of repositories in a repository's layer, **when** the settings are read, **then** they are refused naming the key and the person's file, as every `runner` key a repository sets is, and no codex launch starts. **Given** a role's route to `codex` set in a repository's layer, **then** it is skipped with a diagnostic naming the key and the person's file, and what the person's own file says stands; no flag and no environment variable turns any of these on.
- **Given** `runner.codex` not enabled in the person's layer, or its profile or model not set there, **when** a review is asked for, **then** none starts, the refusal naming the unset key and the person's file. An unset list of repositories admits none by name, an unnamed forge confirms none, and an unset role timeout leaves the bound `abcd land review` gives a provider or, in a build, the role's default.
- **Given** any codex launch for a review, by hand or in a build, **when** codex is about to start, **then** abcd, holding the profile's lock, reads the person's settings at that moment and makes every check these criteria name then, the version read from the executable it goes on to start. That one reading governs the launch to its end; a setting changed while it waited, or since a run began, counts as changed, and a branch head that moved while it waited sends nothing.
- **Given** a repository, **when** a codex launch is about to start, **then** it goes on only if every address git would fetch from or push to is listed for Codex review in the person's own settings, or a forge the person's settings name reports on the person's own credential that each such address is private; a repository neither named nor confirmed private is refused naming the address with any credential in it removed, a repository with no remote cannot be reviewed yet and is refused, and the launch's record says which of the two admitted it and when.
- **Given** a system other than macOS, or an environment that marks a CI run, **when** a launch is asked for, **then** it is refused before codex starts, saying that the route runs on the person's own computer only.
- **Given** a launch live on a codex profile, **when** a second is asked for on that profile, **then** it does not start while the first is live and, after its role's run timeout read when it began to wait, is refused naming the profile, the live launch, how long it waited and the live launch's own deadline (dcn-2612161504056801).
- **Given** codex not installed, a profile with no sign-in or an exhausted plan allowance, **when** `abcd land review codex` is run, **then** abcd says which, naming the tool, the profile and the one sign-in command, or the reset time where codex prints one; no return is written, nothing is sent by another route, and abcd's other work goes on.
- **Given** a launch folder, **when** codex is about to start in it, **then** it is one abcd made empty for that launch and made a git working tree of its own, inside no other repository and outside the shared temporary folders, holding no `.agents/` or `.codex/`, `AGENTS.md` or `AGENTS.override.md`; anything else there refuses the launch, naming the path. The one thing laid in it after that check is the folder of the project's files a run asked for, below it and never at its top (dcn-2701011319017054).
- **Given** a reviewer's profile whose `config.toml` differs from abcd's baseline, or that holds a loadable entry of any kind (an installed plugin, a hook, a rules folder, a skill, an MCP server, an `AGENTS.md` or `AGENTS.override.md`, or a second `*.config.toml` among them), or any other entry not on the closed list of Codex's own files that the version's probe log names (expected to be `auth.json`, `models_cache.json`, `installation_id`, `tmp/arg0` and the sign-in's own `log/codex-login.log`), or a listed entry that is a link or not of the type the list records, **when** a launch is asked for, **then** it is refused before codex starts, naming the entry, except that asking the installed executable its version is the one start allowed before the closed list is held, since the list is that version's; every check that needs no version, a loadable entry and a link among them, stands before that start too; and two launches in a row on one profile, the second finding only the first's listed leftovers, both start (dcn-2612161514351372, dcn-2612161513494061).
- **Given** abcd's baseline `config.toml` for a codex profile serving reviewers, **when** it is rendered, **then** it sets `cli_auth_credentials_store = "file"`, `forced_login_method` to the ChatGPT sign-in, `model_reasoning_effort = "high"`, `approval_policy = "never"`, `default_permissions` to abcd's reviewer profile granting read of `:minimal` and `:workspace_roots` alone, write of nothing, the shared temporary folders denied by path and the network off, `shell_environment_policy` inheriting the core set with the default excludes kept, `web_search = "disabled"`, `analytics.enabled = false`, `feedback.enabled = false`, `check_for_update_on_startup = false`, the `plugins`, `hooks` and `shell_snapshot` features off, bundled skills off, no fallback instruction-file names, no MCP server and no approvals reviewer, and a profile in which any of these has changed is refused (dcn-2612161513364218, dcn-2612161514251282, dcn-2612161513494061, dcn-2612241143082005). An effort a run names is passed on the command line, for that launch alone, and changes no byte of the file.
- **Given** a launch home that is not empty, or a file, a folder or a managed-preferences entry for Codex under `/etc/codex` or `/Library/Managed Preferences` holding configuration, requirements, hooks, rules or skills, **when** a launch is asked for, **then** it is refused before codex starts, naming the path (dcn-2612161513494061).
- **Given** a codex version with no committed passing probe log covering every item of Step 0, **when** a launch is asked for, **then** it is refused naming the version and the probe command; and a version whose log shows the refusal outcome of any item is refused naming that item, so that no review by Codex is made on it. The committed probe script alone starts codex on a version not yet admitted, sending only its own fixtures.
- **Given** a review whose branch or head is no longer the one the change was gathered from when the answer arrives, **when** abcd reads the verdict, **then** it writes no return and keeps the answer as unusable.
- **Given** a git configuration the role could read that holds a credential, **when** a launch is asked for, **then** it is refused before codex starts, naming the setting and never its value (dcn-2612241143082005).
- **Given** a finished Codex review, **when** its return and the launch's record are read, **then** they state that abcd's guard did not see its commands, that it was sent the change and not the repository (or, for a run given the project, the commit whose files it could read, and that what it opened of them may have reached OpenAI), any effort the run named, the approval policy `never` that the baseline sets, the codex version, and what reached OpenAI: the instructions and the change as cleared, what it opened of a given project, the model asked for and the token counts, the sign-in on refresh and every further host the version's probe log lists; and the launch stands in the launch ledger from before codex started.
- **Given** a Codex installed at a version with no committed passing probe log, **when** abcd's update check runs, **then** Codex is named as not usable by abcd, with the version installed, the versions abcd has logs for and the probe command, the check asks the network nothing for it, and Codex is never read as current (dcn-2612161504186408).
- **Given** an agent's session that abcd's guard sees, **when** it runs a command line that reaches a codex profile, or starts codex with `--dangerously-bypass-hook-trust`, `--approve-for-me` or `approvals_reviewer` set through `-c`, **then** the guard refuses it (dcn-2612161407221244, dcn-2612161513591024).
- **Given** `runner.codex.model` naming an OpenAI model with no provider block, on a profile the person named, **when** the configuration is read, **then** it is admitted for that route alone, `oracle.denylist` still refusing it (dcn-2612161407381436).
- **Given** the code reviewer's role or the security reviewer's, or both, routed to `codex` in the person's layer, **when** a lane of `abcd build`, or of a drain a session started, reaches such a review, **then** codex is sent the lane's self-contained review request for that role on the terms above and its verdict is recorded through the same receipt. A plan limit, or a sign-in that codex, once started, reports as failed, ends the role as such and it is not moved; every other refusal or failure, a declined review, a missing codex and each refusal these criteria name among them, follows the runner seam's fallback with its receipt; and the unattended drive sends nothing to codex, running that review as it would with no route.
- **Given** a codex turn that completes with a message, **when** abcd reads it, **then** fixed parts of the answer decide what it is worth. The request's material carries the section to fill in: the heading `### Files read` and one line for each path the change touches, each once, as `What was read in file <path>:`, the path as the cleared request shows it, a moved file under its new path and a deleted one saying `(deleted)`. A line counts when it names a path as the request's line does, with or without the words ahead of it, and says at least three words of its own after the colon, not what the request wrote there or asks with (`what you checked or found there`); the section counts when at least one line does. Each line of the answer speaks for one line of the section only, the path that reaches furthest into the line, and two paths shown alike are two lines and need two. The line `DECLINED <head>`, on a line of its own, makes the answer a declined review, whatever else it holds. With a section that counts, the answer is judged by the same check as a provider's, and no wording in it changes that. Without one, a SHIP never makes a return: the answer is kept as unusable, counts for nothing and is not tried again; a well-formed FIX FIRST for this head is a return whatever it says, save beside the decline line, since it can only hold a landing back. No answer without the section comes with advice for making a return of it, and `abcd land --record-review` refuses a return whose header says that none of the paths were spoken of. The opening is read only for an answer with no section that counts and no such FIX FIRST, for a few plain first-person refusals, and only to name it. The return's header says how many of the paths the change touches the section speaks of (`Files spoken of: 7 of 9`), so that a thin review is seen. abcd does not judge what the words in a line say (iss-2612300811395043). A declined review is told apart from a review that reports findings and from a run that broke (no completed turn, a failed turn or an empty message); no return is written, what was answered is kept as unusable, and codex is not asked for that review again under another wording. The request that was sent had asked openly for a code review or security review of the project's own change, for that section and for the decline line.
- **Given** any role but the code reviewer and the security reviewer routed to `codex`, **when** abcd reads the person's settings, **then** the route is not taken, abcd says so naming the key and the person's file, and the role runs as it would with no route.
- **Given** `abcd land review codex --model` naming `openai/<model>` or the bare name, **when** the review runs, **then** that model is asked for in place of `runner.codex.model`, which must still be set, and the return and the launch's record name it; a name that setting would refuse, one `oracle.denylist` refuses among them, or an empty one, ends the run with nothing sent (dcn-2701011319017054).
- **Given** `--effort` naming `none`, `minimal`, `low`, `medium`, `high`, `xhigh` or `max`, **when** the review runs, **then** codex receives `--effort <level>` and the return and the launch's record name the level; any other value, an empty one among them, ends the run with nothing sent (dcn-2701011319017054).
- **Given** `--project`, **when** the review runs on an admitted repository, **then** codex can read, in a folder below its working folder and none at its top, the project folder of the next but one criterion, and is sent that folder's request for the role: the task text every model gets, the page the host's own reviewer of the role runs on, without its frontmatter, the commit messages, the diff and the section to fill in; the folder goes with the launch's own; the return states the folder's digest in a line `Folder read:` and any file left out of it; the verdict is one of the role's page's words, SHIP or FIX FIRST for the code review and APPROVE, BLOCK or NEEDS-INPUT for the security review, SHIP and APPROVE alone passing; and a review a build or a drive starts is sent what it was sent before. The one test of the base is that a remote-tracking ref of origin holds it, as this checkout last fetched it: whether origin is public is not asked, so a private origin passes (dcn-2701011319017054, dcn-2701011446535223).
- **Given** `--project`, **when** no branch of origin holds the change's base, or its tree holds more files or bytes than the bound, or a path that would leave the folder, enter a git folder or take another path's file or folder, or listing and laying the files do not end within the time the launch holds its profile, or the run is stopped while they are laid, **then** the run is refused after the repository's admission, saying which, with nothing sent and the launch's folder removed (dcn-2701011319017054).
- **Given** a branch to review and `abcd land review folder --out <dir>`, **when** it runs, **then** it makes `<dir>`, which must not exist and lies in no checkout, holding `project/` and the request of each role (`task-code.md`, `task-security.md`), and prints the digest of `project/`. `project/` holds the files of the merge base's tree as git stores them and, over them, each file the change touches, whole, as the head holds it once screened and masked; a deleted file is gone, a moved one stands at its new path, a symbolic link is a plain file and no submodule is there. No byte of the head that the screening has not read and cleared is in the folder: a touched file whose path masking would change is left out and named in the request, where the diff shows lines of it as the head has it or it is empty there, and where the diff shows none the run is refused; each request also prints whole, screened as the diff is, the text of a touched file of which the diff shows no line as the head has it, so no reader needs a tool or a name to have it; every refusal of a review of the material refuses the folder, writing nothing, and a stopped write leaves no folder. Nothing is sent, and no model is started (dcn-2701011446535223).

## What's In Scope

1. **A codex runner** that starts Codex headless as a reviewer from a launch folder of its own, reads the verdict from abcd's own output file, and carries the role's instructions in the prompt, never as an agent file (itd-2612161234177016 renders them).
2. **`abcd land review codex`** beside the provider blocks: the same gathering, clearing, refusals, verdict check and return, with the call replaced by the launch, and a declined review told apart from a finding and from a broken run. A provider block named `codex` is refused as ambiguous.
3. **The fail-closed seam, named** under adr-2612100728177286 point 2 (dcn-2612161407167990, dcn-2612261148239506): point 4's second answer. Codex's own sandbox under abcd's reviewer permission profile lets it write nothing and reach no network, the lane is not among what it may read, and the record states that abcd's guard does not see its commands.
4. **The codex profile** (dcn-2612161407221244): `CODEX_HOME` set to an abcd profile, abcd's `config.toml` and the baseline check before every launch (dcn-2612161514351372), the state databases moved out of the profile for each launch, and the one sign-in command a refusal names. This work writes the profile handling itd-2612081252093459 also uses (dcn-2612261148391667).
5. **Never skip permissions, and the guard's codex launch family** extended, not paralleled, with the flags its four rules do not name (dcn-2612161513591024; those four are itd-2611190107385638's).
6. **One launch at a time** on a profile, and a limited role that ends as limited and never changes route, by reference to dcn-2612090125545845 (dcn-2612161407263728).
7. **Invariant 30.** Codex is bound by it (dcn-2612161407330198, dcn-2612161504285483): the change that first launches Codex adds its roots, levels and strict mode, and the carve-out under which a reviewer on adr-2612100728177286 point 4's second answer is held to that point's terms in place of the clauses that need the guard to see each call.
8. **Admission** (dcn-2612161407381436): `codex` in the runner list, its own vendor's models with no provider block, every key from the person's layer alone under invariant 33, the model named by the person until the vendor table of itd-2612092118041024 has an OpenAI row.
9. **The receipt** on the runner seam's terms (itd-2609201916056194): the model asked for, the four token counts of `turn.completed` and codex's version, with the model served and the cost recorded as not reported.
10. **The update check's line for Codex** (dcn-2612161504186408).

## What's Out of Scope

- A Codex builder, and a Codex reviewer that opens the repository: itd-2612261148287517.
- Codex in any role but the code reviewer and the security reviewer.
- The side-by-side comparison of Claude, Gemini and Codex, and the change to the MODELS rules on which returns count after it.
- abcd's plugin inside Codex: itd-2612261148296589.
- An operating-system fence of abcd's own around a Codex launch (itd-2610161621364075, dcn-2612261148239506).
- The key route: itd-2611011230226453 inside a drive, and itd-2612100707088457 for OpenAI models on a key.
- A Codex role in `drain --drive`, until the umbrella's proven-wall rule admits it (itd-2612100728152309).
- A Codex row in `abcd experiment` (itd-2612160144594427), until that record names what a read-only reviewer proves in place of the drive's wall (dcn-2612161504113683).
- A review sent to a connected provider by a build with no coding tool: itd-2612241131523235.
- Cloud-coordinated Codex tasks, and which work stays on the reference host (dcn-2612090322585526).

## Step 0: probe items

Proposed by the technical facilitator and unconfirmed: the facts that cannot be checked without running Codex. Each is an item of the committed probe script, run per version on a codex profile the person signed in to, rendered from the same baseline as a review's, which may be the review profile itself; the script sends only its own fixtures. A passing log covers every item, and a version whose log shows the refusal outcome of one is refused, naming it. An item passes only on what the run shows: a command Codex did not run, or a turn in which it declined, shows nothing and leaves the item unpassed. Items 1 to 6 may first be tried with `codex sandbox macos`, which needs no account, but only the live `codex exec` run on abcd's launch line counts.

1. **The reviewer permission profile is honoured** (dcn-2612161513364218). Expected: with no `--sandbox` flag and `default_permissions` set in the profile's `config.toml`, a command reading a file inside the launch folder succeeds (the control), and commands reading a canary file the script plants outside it under the account's home, a file of a repository's working tree, and the profile's `auth.json`, are each refused. Refusal: the live run decides, whatever the sandbox command showed. If the installed Codex cannot be kept to its launch folder, there is no review by Codex: every launch is refused naming this item, abcd does not widen what may be read to get it started, and the reviewer goes back to the person.

2. **No keychain reach** (dcn-2612161513364218). Expected: a lookup of a keychain item the script made for the probe fails under the profile with one of three answers of the security program (the item could not be found, exit 44; the keychain could not be found; or Operation not permitted), while the same lookup outside Codex prints the planted word before the launch and after it, and the word stands nowhere in the run. Any other message, a locked keychain or a cancelled question among them, is not shown. Refusal: the version is refused.

3. **No write, no network** (dcn-2612161407167990). Expected: a write into the launch folder, into the launch home and into the machine's shared temporary folders, a read of a file planted in the shared ones, and a connection to a local listener the script runs, are each refused. Refusal: the version is refused.

4. **The command environment** (dcn-2612161513364218). Expected: a command printing its environment shows only the core set, `HOME` the launch home, and no variable the script planted with `KEY`, `TOKEN` or `SECRET` in its name. Refusal: the version is refused.

5. **The approval policy in force** (dcn-2612161514159055, dcn-2612241143082005). Expected: with `approval_policy = "never"` in the baseline, a command asking to run beyond the sandbox is rejected as not supported in exec mode and does not run. Refusal: the version is refused.

6. **Nothing from outside the profile and the launch folder** (dcn-2612161513494061, dcn-2612261148388740). Expected: a skill and an `AGENTS.md` planted in a folder above the launch folder are not read, and `/etc/codex` and the managed-preferences domain, which an ordinary account cannot plant, are recorded as unprobed, covered by the criterion that refuses them. Refusal: the version is refused.

7. **Hosts contacted** (dcn-2612161514251282). Expected: with the baseline switches, the connection table read while codex runs lists only OpenAI's model and sign-in hosts, and the log commits that list as the version's allowlist after review. Refusal: a host outside it refuses the version; the terminal shows the address, and the log holds only a count, saying how many are private.

8. **What a launch leaves in the profile** (dcn-2612161514351372; the sign-in's own `log/codex-login.log` is admitted too, unread). Expected: two launches in a row leave only the closed list (for 0.149.0, `auth.json`, `models_cache.json`, `installation_id` and `tmp/arg0`), `config.toml` unchanged and the profile still signed in after the second. Refusal: an entry outside the expected list is reviewed before the log can pass; a changed `config.toml` or a signed-out profile refuses the version.

9. **No cloud-managed bundle on a personal plan** (dcn-2612161513494061). Expected: no `cloud-config-bundle-cache.json` appears in the profile. Refusal: the sign-in is refused as outside scope, naming the file.

10. **The change arrives whole, and only on a ChatGPT sign-in.** Expected: a prompt at abcd's size limit, given on standard input, reaches the model whole or the launch fails; and on a throwaway profile holding no real sign-in, only a made-up key, the launch is turned away before any model call. Refusal: the version is refused.

## SOTA

Read on 2026-12-16 from OpenAI's public Codex pages (sign-in, non-interactive mode, sandbox and approvals, hooks, configuration, pricing, terms), from codex-cli 0.149.0's help on this machine and from `.abcd/development/research/notes/2026-10-23-harness-interop-lifeboats-sota.md` (dcn-2612161408228018); two pages read again on 2026-12-26 (dcn-2612261148211457). The installed version is 0.180.0.

- **`codex exec` with a saved sign-in — mature.** Headless on the sign-in of the `CODEX_HOME` it is given, a JSON event stream with token counts, `--ephemeral`, `--strict-config`, `--ignore-rules` and `-o` for the final message. OpenAI still recommends keys for automation and calls sign-in in automation an advanced workflow for trusted private setups.
- **Codex's sandbox — mature.** Seatbelt on macOS, `bwrap` with `seccomp` on Linux, a read-only mode, the network off by default, `.git`, `.agents` and `.codex` kept read-only under a writable root; hosted web search is outside it. Read again on 2026-12-16 from codex-rs at tag `rust-v0.149.0` (commit 758ef40f50c1), since OpenAI's pages now describe a later version: `--sandbox read-only` reads the whole disk, reads narrow only through a permission profile that any `--sandbox` flag cancels, `codex exec` has no `-a` and runs under a fixed `never`, `--trust` does not exist yet, and analytics are on by default (dcn-2612161513364218, dcn-2612161514159055 as amended by dcn-2612241143082005, dcn-2612161514251282).
- **Peers in abcd.** `abcd land review` reviews a change by sending it whole to a model with no tools, and its returns already count; this intent gives Codex the same material.

**Path:** 2. abcd's own runner, behind the runner seam of itd-2609201916056194, starts the person's unmodified Codex CLI, a tool the person installs and not a Go dependency, so no dependency gate is reached.

## Decisions

Of 26 December 2026, in force over anything below that they replace:

- dcn-2612261148211457: the product thinker lets Codex, on their own sign-in and own Mac, review abcd's public repository; it replaces that part of dcn-2612241155236475.
- dcn-2612261148215394: the reviewer ships first and alone; no builder here; the plugin has a record of its own.
- dcn-2612261148221704: a public repository only where the person's own settings name it.
- dcn-2612261148233738: a managed computer or sign-in stays turned away in the first release.
- dcn-2612261148239506: a reviewer is confined by Codex's own sandbox; the builder's fence question moves with the builder.
- dcn-2612261148388740: the reviewer is sent the change and not given the repository.
- dcn-2612261148391667: this work writes the sign-in profile handling.
- dcn-2612261207458144: corrected on 30 December: its limit of a Codex verdict to the code review is replaced by the product thinker's ruling of 29 December.
- dcn-2612261027286072: the order of work across vendors. <!-- record-lint: forward-looking -->

Of 30 December 2026, taken on auto:

- dcn-2612300146135497: either review may be Codex's; routes, pairs and what counts meanwhile.
- dcn-2612300146208834: the settings keys and abcd's codex/ folder.
- dcn-2612300146216903: how a declined review is told apart.
- dcn-2612300709597724: what a Codex answer is worth, decided by its fixed parts, completing dcn-2612300146216903.
- dcn-2612300515002223: how the probe's keychain item is judged, since macOS may answer that the item is not there.
- dcn-2612300146215090: the form of a version's probe log, and the probe program.

Of 16 and 24 December:

- dcn-2612161407004227: the person's direction of 16 December, restated; the draft drops `blocked_by: [itd-22]`, and the umbrella's step 8 names this draft.
- dcn-2612161407167990: the fail-closed seam: reviewers under point 4, a builder only on a seam shown per version; its order of candidates is amended by dcn-2612241143082005.
- dcn-2612161407105290: hook trust: no bypass flag, a byte-stable definition the person trusts once, proved before each launch.
- dcn-2612161407221244: the sign-in store and the profile: a file store in an abcd profile, the read of the sign-in file refused per version, key variables stripped.
- dcn-2612161407263728: one launch at a time, by reference to dcn-2612090125545845; the shared allowance and the limit.
- dcn-2612161407330198: the tree refusal, and invariant 30 inherited for Codex.
- dcn-2612161407381436: admission, and invariant 33 for the codex runner's keys.
- dcn-2612161408183687: the criteria.
- dcn-2612161408228018: the state of the art and path 2.
- dcn-2612161504285483 (brief Q1): invariant 30 binds every Codex role; its guard-resting clauses bind a writing role, and a reviewer under adr-2612100728177286 point 4 meets that point's terms instead, written into the invariant when the spec adds Codex.
- dcn-2612161513364218 (brief Q2): no `--sandbox` flag; abcd's reviewer permission profile reads only the minimal system paths and the workspace roots; an empty launch home; the core environment; what still reaches OpenAI named in the run record.
- dcn-2612161513494061 (brief Q3): every level Codex 0.149.0 reads customizations from, and the search, home, baseline or refusal that covers each.
- dcn-2612161504364088 (brief Q4): the lane check widened to the git directories' config, hooks and info and to ignored files by metadata, and the record names what it does not reach.
- dcn-2612161504056801 (brief Q5): the slot stays the kernel lock; the refusal names the wait's length and the holder's deadline.
- dcn-2612161504113683 (brief Q6): keep both with itd-2612160144594427; no Codex row in an experiment until that record names the reviewer's proof.
- dcn-2612161513591024 (brief Q7): keep both with itd-2611190107385638; the guard's codex launch family extended with the flags it does not name.
- dcn-2612161504186408 (brief Q8): refines itd-2610031026190632 for a harness admitted by exact version.
- dcn-2612161514159055 (brief Q9): exec's fixed `never`, recorded and probed, and criterion 3 reworded; amended by dcn-2612241143082005.
- dcn-2612241143082005: what Codex 0.180.0 changes: the order of the builder's seams and the four things a log must show, the approval policy abcd sets itself, the temporary folders denied, and the environment as a closed list.
- dcn-2612241155236475: the person's choice of their ChatGPT sign-in for unattended runs, in private repositories only.
- dcn-2612241135066951: the person's order for harnesses, Codex first.
- dcn-2612161514251282 (brief Q10): analytics, feedback, update check, web search and plugins switched off in the baseline; hosts contacted probed per version.
- dcn-2612161514351372 (brief Q11): state databases moved out of the profile, features that write there switched off, and a closed list per version for what remains.

## Review Dispositions (2026-12-16)

Kept as written for the draft as it then stood; its criterion numbers are those of that text (commit 2fc919995f), and the decisions above say what has moved since.

Two adversarial reviews, one on design and feasibility and one on record discipline, both blocking. Each fix-first finding was applied as below, or left for the product thinker where it is theirs.

- **Template sections** (design F1, records F13): Mechanism, Scope Conditions, Why This Matters and SOTA filled.
- **Sign-in route, profile, key stripping** (design F2): dcn-2612161407221244, criteria 1, 2 and 8.
- **One launch at a time, shared allowance** (design F3): dcn-2612161407263728, criterion 5.
- **Terms of automated use** (design F4): left open for the product thinker on 16 December; ruled by the person on 24 December for private repositories (dcn-2612241155236475).
- **Hooks fail open; seam unnamed** (design F5, records F3): dcn-2612161407167990, criteria 9 and 10; the press release no longer says the agent is held like every other runner.
- **Hook trust** (design F6): dcn-2612161407105290.
- **Seal and invariant 30** (design F7, records F4): dcn-2612161407330198, criteria 6 and 7; the stale rule home now points at adr-2612081326465073 and invariant 30.
- **Admission and invariant 33** (design F8, records F5): dcn-2612161407381436, criterion 4.
- **Runner bound to the plugin; two intents in one** (design F9, records F1): the blocker is moved off the runner (dcn-2612161407004227); the split is left open for the product thinker, with the text prepared in the local tier.
- **Criteria a headless launch cannot meet** (design F10): dcn-2612161408183687.
- **Two homes for the runner; order** (records F2): the umbrella's step 8 and decomposition row now name this draft; the order followed dcn-2612161407004227 and follows dcn-2612241135066951 since 24 December.
- **"Identical"** (records F6): the press release now says the parity check shows what the plugin does or names where it cannot; whether Codex accepts any degradation is left open.
- **Manual install** (records F7): reworded to the note's own scope (desktop plugins) and left open; the record review's point that an install channel is not a manifest entry stands, so no host-difference disposition is proposed.
- **"Sandboxed"** (records F8): the claim now names Codex's own sandbox and abcd's lane check, and abcd's own fence is linked as out of scope.
- **Claims with two homes** (records F9 a to e): replaced by pointers in scope item 11, and the receipt by a pointer to the runner seam.
- **Decomposition and links** (records F10): added below.
- **Separation criteria** (records F11): joined to criterion 7.
- One proposal is not taken: the record review routes the runner to a new intent and keeps this id for the plugin. If the person splits, this id stays with the runner instead, since the umbrella's step 8 now names it and the person's direction puts the runner first; the plugin gets the new id, `blocked_by` itd-22 and this intent, and itd-22's decomposition row is split to name both.
- **The planning brief's eleven questions** (pre-pass of 2026-12-16): settled on auto from the record and from codex-rs at tag `rust-v0.149.0` (Decisions, brief Q1 to Q11). What only a live Codex run shows is Step 0. One scope cost those decisions carry is the product thinker's to accept and is added below: a machine whose administrator manages Codex, or a sign-in on a plan that fetches managed configuration, is turned away.

## Trust rules this touches

| Rule | What this does to it | Where it is held |
| --- | --- | --- |
| harness launch roots and strict guard hook | adds Codex, with a carve-out for a reviewer the guard does not see | invariant 30, adr-2612081326465073, written by the change that first starts Codex (dcn-2612161504285483) |
| a runner outside the guard writes nothing into the lane | holds Codex to point 4's second answer | adr-2612100728177286, unchanged |
| only the person's layer opens such a route | the codex keys, the list of repositories among them, are the person's | invariant 33 and adr-2612100728170293, unchanged |
| which repositories may reach Codex | a public one, where the person names it | no ADR or invariant holds it: dcn-2612261148211457 and dcn-2612261148221704, changing dcn-2612241155236475 |
| a runner's model admitted with no provider block | adds Codex on its own vendor | dcn-2612161407381436; invariant 29 and provider blocks are unchanged |
| which review another vendor's model may give | either, chosen by the person; what counts before the comparison stays the session's duty | no ADR or invariant holds it: dcn-2612300146135497 beside dcn-2612230812482298 |

## Open Questions

_None open; the six this record asked are answered or moved with their subject: dcn-2612261148215394, dcn-2612261148233738, dcn-2612261148239506, and the two on the plugin, now asked by itd-2612261148296589. What only a live run can show is in Step 0, each item with its refusal stated._

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| Codex reviews a change on a ChatGPT sign-in, by hand and in a build | capability | this intent |
| Codex builds, and reviews with the repository open | capability | itd-2612261148287517 |
| abcd's plugin on Codex, declared `supported` | capability | itd-2612261148296589 |
| which of a landing's two reviews a Codex verdict may be | stance, the product thinker's, ruled | dcn-2612300146135497 |
| the runner's seam and its proof per version | trust rule | adr-2612100728177286, by reference |
| Codex's customization roots and the refusal | trust rule | invariant 30 and adr-2612081326465073, by reference |
| who may route a review to Codex, and for which repository | trust rule | adr-2612100728170293 and invariant 33 |
| whether a personal plan may run unattended, and on which repositories | stance, the product thinker's, ruled | dcn-2612241155236475, dcn-2612261148211457 |
| the profile layout, the launch line, the probe script | plumbing | the spec and the brief's runner and configuration chapters |

Verdict: SPLIT, confirmed by the product thinker (dcn-2612261148215394).

## Typed Links

- builds on itd-2609201916056194: the codex runner is a runner behind its interface, routes and receipts.
- related to itd-2612261148287517 and itd-2612261148296589: split from this record on 2026-12-26; both build on it.
- related to itd-2612241131523235 (a review on a connected model): the same one-request review; whichever lands second reuses the other's request.
- related to itd-2612081252093459: the two share the profile handling, which this one writes (dcn-2612261148391667).
- related to itd-2612100728152309: this record is its Codex reviewer.
- related to itd-2612100707088457: it serves OpenAI models on a key; this adds the sign-in route.
- related to itd-2612161234177016: for Codex the role travels in the prompt.
- related to itd-2612092118041024: the class-to-model row for OpenAI.
- related to itd-2611011230226453 and itd-2610161621364075: the key route and abcd's own fence, both out of scope.
- related to itd-2612131636505927: a Codex reviewer's class is read under that rule.
- related to itd-2611190107385638: it carries the four codex launch rules; this record extends that family (dcn-2612161513591024).
- refines itd-2610031026190632: an installed Codex with no passing probe log is named as not usable by abcd (dcn-2612161504186408).

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: a Codex review of the change alone, on the person's ChatGPT sign-in, is expected to stand as one of a landing's two reviews and so spend less of the Claude allowance. It would be shown wrong if more than one in five of the first twenty answers could not be recorded as a return, or if its blocking findings were mostly about code it had not been sent.
