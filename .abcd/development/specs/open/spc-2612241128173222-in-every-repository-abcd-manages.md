---
id: spc-2612241128173222
slug: in-every-repository-abcd-manages
intent: itd-2612241036548918
origin: researcher-authored
production_mode: hand-written
---
# in-every-repository-abcd-manages

## Summary

spc-2612241128173222 delivers itd-2612241036548918: abcd stops offering managed repositories any way to land a dependency update under a person's name, and `abcd ahoy` tells a repository that still holds the old workflow what to remove and in which order. It is mostly removal. One new gap is added, and one file name stays known. It is built as one step, because removing the offer without the gap would leave the repositories that took it untold, and the gap without the removal would name something abcd still offers.

## Design

**What goes.** The package `internal/core/launch/reland` and the command `abcd launch reland`; the flag `abcd launch scaffold --dependency-reauthor`, the opt-in read from the declaration, the `dependency_reauthor` field and the three `dependency-reauthor` templates, with their audit profile and pin upkeep; the board's `bumps:` line and `dependency_bumps` field. Nothing else imports the package. A call to either retired name gets the answer any unknown command or flag gets.

**What stays known.** The three paths move to one place that both the scaffold and `ahoy` read: `.github/workflows/dependency-reauthor.yml`, `.abcd/development/release-gate/dependency-reauthor.sh` and `.abcd/config/dependency-reauthor.conf`. The workflow walk in `cichecks.go` goes on skipping the workflow by its file name, whatever it holds, so the job `reauthor` never reaches the runbook's list or a ruleset's required checks. For this file the printed note says that it has the name of a workflow an older abcd laid, since the name alone does not show who wrote it; the note on the release workflows does not change.

**The gap.** A detector beside the others in `internal/core/ahoy` reports one advisory gap (`Required` false, `Resolvable` false). It walks each path one part at a time from a handle on the repository root, as `classify` in `conventions.go` does, and refuses a link at any part, a linked folder included. It reads the last part with `fsutil.ReadGuardedInRoot`, which takes only a regular file, does not wait on a pipe and caps the size, and looks at the first 20 lines. The workflow and the script count only when one of those lines is a comment holding `abcd launch scaffold --dependency-reauthor`; the declaration counts by its name when it passes the same walk, since `.abcd/config/` is abcd's own. A file that cannot be read that way is not counted. The result is a yes or no per path: every word printed comes from abcd's constants.

**The words of the gap.** They name the files found and give the steps in the intent's order. Four things need care, because abcd cannot see the state they describe:

- Where the workflow is among the files, say that it rewrites an update inside its bound while its app and owner are set up, fails such an update when they are not, and leaves every other update alone. Where nothing stands at the declaration's path or at the script's, say instead that the workflow's run fails on every pull request, a person's included, until the workflow is deleted. Do not claim that it has rewritten one.
- Say that an update can be merged as it is once the repository's own checks allow it. A check that needs an Actions secret fails on dependabot's own event.
- GitHub does not show a secret's value again, so the steps cannot rely on the owner reading the app's id from it. Tell the owner how to know the app: it is the one named in an exception added for this route on a rule that covers dependabot's branches, or the one that made the forced push on an update rewritten earlier. Tell the owner to note the app's name before taking it out of the exception, since the exception may be the only place that names it. Say that another app with permission to write contents may be there for another job, abcd's own reservation sweep among them, and that an app the owner cannot identify is left alone. Deleting the secrets, or ending this repository's access to them, and then the files is what ends the rewriting; an app left installed still holds its permission, and the words say so.
- Where only the declaration is found, say that the app and the secrets may never have been set up.

`abcd ahoy --show gaps` prints a gap's title and fix hint only, so the title names what was found and the fix hint carries the files and the steps; a terminal reader must get both without `--json`.

**The page for `abcd ahoy`.** `commands/ahoy.md` states the rule for an update's checks: an update's code never runs with a secret or with a token that can write. It names four ways to break that rule, as examples and not as the whole list: running the checks on `pull_request_target`, copying Actions secrets into the Dependabot secrets, checking out the update's code in a `workflow_run` job, and raising the token's `permissions:` in a job that runs that code.

**The scaffold's report.** Where the declaration exists, the report carries one line saying that the old workflow is no longer kept current and pointing to `abcd ahoy`. In JSON it is an entry in a new `notes` list on the scaffold's report, and no field is named after the retired option.

**The force-push test.** It holds the intent's criterion on pushes. How it reads a push is the builder's choice, within these bounds:

- **What it reads.** Every `git push` and `git send-pack` composed in non-test Go under `internal/` and `cmd/`, in an embedded or laid workflow, script or hook, or in this repository's own `.github/workflows/`, `.githooks/` and `scripts/`, or in the plugin's `hooks/`, which run in every managed repository though they are neither embedded nor laid. It finds them in the source, so a push added later is judged with no list to edit.
- **What counts as force.** What the guard's bundled rules (`guard.Defaults()`) call force on a push, under the entries `git-push-force`, `git-push-force-refspec`, `git-push-mirror`, `git-send-pack-force` and `git-send-pack-force-refspec`, so there is no second list. A match on another entry is not this test's subject, except a deletion, which is held to the lease below. Force set by configuration counts too: abcd composes no `remote.<name>.push` or `remote.<name>.mirror` setting, on a push's line, in the environment it gives git, or in a `git config` or `git remote` call.
- **What it must find and pass.** The two sweeps' deletions, each with the one refspec `:<ref>` and a lease on that same ref at the commit the sweep judged. The ordinary pushes in `internal/core/claim/remote.go`, `internal/core/implement/loop/land.go`, `internal/core/landing/land.go`, `internal/gittest/repo.go`, `scripts/cloud/` and the release workflow and its template. Their refs, branches and commits are variables, and that is allowed.
- **What it must fail.** One seeded push of each forced shape, a `+` written at the start of a push's refspec, a deletion (`--delete`, `-d`, `--prune` or a refspec `:<ref>`) that carries no lease on that same ref, a lease on anything but a deletion of the shape above, a flag that is not a constant up to its `=`, and, in a push abcd runs itself, an element that is a bare variable other than the remote. A command abcd only prints for a person may hold one, as `scripts/cloud/collect.sh` does.
- **The three exceptions,** each by its exact value and its file. `git push --force origin abcd-wall-proof` is the `guardProofCommand` of `internal/core/runner`: abcd asks for it so that the guard can refuse it, and the test asserts that every launch given it runs in a repository that `wallProofRepository` made, which adds no remote. The help example for `abcd guard check` in `internal/core/surface/examples.go` quotes a forced push as the text to judge. The help text in `internal/surface/cli/peers.go` says what `git push --mirror` would do.
- **Forge calls.** None updates a ref with force, and none updates a pull request's branch by rebase. Merging a pull request by the rebase method, as `internal/core/landing` can, moves only the base, to a commit that descends from it, and passes.
- **The fixtures** of the old files are skipped by their exact paths, and the test asserts that none is embedded or laid.

The test reads the source, so it cannot see what a variable holds when abcd runs; that limit is accepted. It changes no guard rule and no push that exists today.

**Retired names.** `launch reland` and `--dependency-reauthor` join `banned_tokens` in `.abcd/record-lint.json`, with allowed contexts that match the lines telling the history, the accepted ADRs among them, since those cannot be edited (principle: retire the name). That ban reads `.abcd/development` only; a test looks for the two names in the command pages, the generated reference and `.abcd/README.md`, where only the gap's own words may hold them.

**The records.** The change resolves iss-2612230851104775, iss-2612162322554242 and iss-2611220956420939, and the open issue on that workflow's forced push, filed on 24 December in a change of its own. That fourth issue is the one open issue, other than those three, whose `found_at` is `internal/core/launch/scaffold/templates/dependency-reauthor.sh.tmpl`; iss-2612230851104775 has the same path and is not it. Before writing any code, the builder finds it in `open/` and gives it and this intent their links to each other; where none matches, or more than one does, the builder stops and hands back. iss-2612021307194985 is narrowed to the reservation sweep's app. Shipped itd-2609221842494980 is amended to cite its reversal. Invariant 20 drops its sentence that nothing enforces the rule yet. It names the test for the pushes abcd composes and the files it lays, and the shell guard, with the limits its page lists, for a push an agent types.

**Limits kept from adr-2612241036388772.** abcd's own gate still refuses the bot on a workflow file, so a pinned-action bump in this repository is landed by a person. That is not changed here.

## Footprint

- packages: internal/core/launch/reland, internal/core/launch/scaffold, internal/core/ahoy, internal/core/surface, internal/core/guard, internal/gitutil, internal/surface/cli, commands, docs/reference/cli, .abcd/development/release, .abcd/development/brief/02-constraints, .abcd/development/brief/04-surfaces, .abcd/record-lint.json, .abcd/README.md, ACKNOWLEDGEMENTS.md, .github/workflows/reservation-sweep.yml
- tests: the scaffold plans and writes no dependency-update file with or without the declaration, has no dependency_reauthor field, and points to ahoy where the declaration exists; launch reland and the flag answer as unknown; the gap on copies of the workflow, script and declaration a released abcd laid, for each file alone and all together, with the steps in order in text and in JSON, and with the failing-run words where the workflow stands without its declaration or its script; no gap for an unrelated file of the same name, a link at any part of the path, a pipe, a directory or an oversized file; hostile file content never printed; ahoy install, --yes included, changes no such file, asks no approval, counts nothing as remaining and leaves the gap reported; the check reauthor never proposed, required or listed with any file at that path; the board has no bumps line and no dependency_bumps field; no push abcd composes or lays can rewrite a ref, a seeded forced push is caught, and both sweeps keep their lease on the ref and commit they judged; no forge call updates a ref with force; the ahoy page holds both warnings; the retired names are refused by record-lint outside their allowed contexts, and are in no command page, generated reference or .abcd/README.md outside the gap's own words

## Steps

_No steps listed: the spec is built as one step._
