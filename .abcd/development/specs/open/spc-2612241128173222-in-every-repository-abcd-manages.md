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

**The gap.** A detector beside the others in `internal/core/ahoy` reports one advisory gap (`Required` false, `Resolvable` false). It walks each path one part at a time from a handle on the repository root, as `classify` in `conventions.go` does, and refuses a link at any part, a linked folder included. It checks that the last part is a regular file within a fixed size before it opens it, so a pipe cannot hold the run, and reads the first 20 lines. The workflow and the script count only when one of those lines is a comment holding `abcd launch scaffold --dependency-reauthor`; the declaration counts by its name when it passes the same walk, since `.abcd/config/` is abcd's own. A file that cannot be read that way is not counted. The result is a yes or no per path: every word printed comes from abcd's constants.

**The words of the gap.** They name the files found and give the steps in the intent's order. Four things need care, because abcd cannot see the state they describe:

- Where the workflow is among the files, say that it rewrites an update inside its bound while its app and owner are set up, fails such an update when they are not, and leaves every other update alone. Do not claim that it has rewritten one.
- Say that an update can be merged as it is once the repository's own checks allow it. A check that needs an Actions secret fails on dependabot's own event.
- GitHub does not show a secret's value again, so the steps cannot rely on the owner reading the app's id from it. Tell the owner how to know the app: it is the one named in the rule exception of the first step, or the one that made the forced push on an update rewritten earlier. Say that another app with permission to write contents may be there for another job, abcd's own reservation sweep among them, and that an app the owner cannot identify is left alone. Deleting the secrets, or ending this repository's access to them, and then the files is what ends the rewriting; an app left installed still holds its permission, and the words say so.
- Where only the declaration is found, say that the app and the secrets may never have been set up.

`abcd ahoy --show gaps` prints a gap's title and fix hint only, so the title names what was found and the fix hint carries the files and the steps; a terminal reader must get both without `--json`.

**The page for `abcd ahoy`.** `commands/ahoy.md` warns against the two unsafe ways to give an update's checks more rights: running them on `pull_request_target`, and copying Actions secrets into the Dependabot secrets.

**The scaffold's report.** Where the declaration exists, the report carries one line saying that the old workflow is no longer kept current and pointing to `abcd ahoy`. In JSON it is an entry in a new `notes` list on the scaffold's report, and no field is named after the retired option.

**The force-push test.** The list of pushes is derived from the source, not written by hand, so a new push is judged as soon as it is added: every string slice or call in non-test Go under `internal/` and `cmd/` that composes a `git push`, every embedded or laid workflow, script and hook, and this repository's own `.github/workflows/`, `.githooks/` and `scripts/`. It judges each push with the guard's own rules (`Registry.Check` in `internal/core/guard`), so one list says what a forced push is, and adds one rule of its own: a lease only on a deletion. A flag or refspec it cannot resolve to a constant, or to a named ref or commit, fails the test. One forced push is excepted by name: `guardProofCommand` in `internal/core/runner`, which abcd sends only for the guard to refuse, in a repository with no remote. One forced push of each shape is seeded and must be caught. For each of the two sweeps it asserts one refspec, `:<ref>`, and one lease, `--force-with-lease=<the same ref>:<commit>`, with the commit the sweep judged; a bare lease, a lease with no commit, a lease on another ref or a second refspec fails. A second assertion covers forge calls that update a ref: none asks for force. The fixtures of the old files are skipped by their path.

**Retired names.** `abcd launch reland` and `--dependency-reauthor` join `banned_tokens` in `.abcd/record-lint.json`, with allowed contexts that match the lines telling the history, the accepted ADRs among them, since those cannot be edited (principle: retire the name). That ban reads `.abcd/development` only; a test looks for the two names in the command pages, the generated reference and `.abcd/README.md`, where only the gap's own words may hold them.

**The records.** The change resolves iss-2612230851104775, iss-2612162322554242 and iss-2611220956420939, and the open issue on that workflow's forced push, filed on 24 December in a change of its own. Its `found_at` is `internal/core/launch/scaffold/templates/dependency-reauthor.sh.tmpl`. Before writing any code, the builder finds that one issue in `open/` and gives it and this intent their links to each other; where no open issue matches, or more than one does, the builder stops and hands back. iss-2612021307194985 is narrowed to the reservation sweep's app. Shipped itd-2609221842494980 is amended to cite its reversal. Invariant 20 drops its sentence that nothing enforces the rule yet and names the test that does.

**Limits kept from adr-2612241036388772.** abcd's own gate still refuses the bot on a workflow file, so a pinned-action bump in this repository is landed by a person. That is not changed here.

## Footprint

- packages: internal/core/launch/reland, internal/core/launch/scaffold, internal/core/ahoy, internal/core/surface, internal/core/guard, internal/gitutil, internal/surface/cli, commands, docs/reference/cli, .abcd/development/release, .abcd/development/brief/02-constraints, .abcd/development/brief/04-surfaces, .abcd/record-lint.json, .abcd/README.md, ACKNOWLEDGEMENTS.md, .github/workflows/reservation-sweep.yml
- tests: the scaffold plans and writes no dependency-update file with or without the declaration, has no dependency_reauthor field, and points to ahoy where the declaration exists; launch reland and the flag answer as unknown; the gap on copies of the workflow, script and declaration a released abcd laid, for each file alone and all together, with the steps in order in text and in JSON; no gap for an unrelated file of the same name, a link at any part of the path, a pipe, a directory or an oversized file; hostile file content never printed; ahoy install, --yes included, changes no such file, asks no approval, counts nothing as remaining and leaves the gap reported; the check reauthor never proposed, required or listed with any file at that path; the board has no bumps line and no dependency_bumps field; no push abcd composes or lays can rewrite a ref, a seeded forced push is caught, and both sweeps keep their lease on the ref and commit they judged; no forge call updates a ref with force; the ahoy page holds both warnings; the retired names are refused by record-lint outside their allowed context

## Steps

_No steps listed: the spec is built as one step._
