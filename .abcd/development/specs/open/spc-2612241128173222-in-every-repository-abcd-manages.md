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

**What stays known.** The three paths move to one place that both the scaffold and `ahoy` read: `.github/workflows/dependency-reauthor.yml`, `.abcd/development/release-gate/dependency-reauthor.sh` and `.abcd/config/dependency-reauthor.conf`. The workflow walk in `cichecks.go` goes on skipping the workflow by its file name, whatever it holds, so the job `reauthor` never reaches the runbook's list or a ruleset's required checks. Its printed note says the file is one an older abcd laid.

**The gap.** A detector beside the others in `internal/core/ahoy` reports one advisory gap (`Required` false, `Resolvable` false). It opens each path through a handle on the repository root, follows no link, takes only a regular file within a fixed size, and reads the first 20 lines. The workflow and the script count only when one of those lines is a comment holding `abcd launch scaffold --dependency-reauthor`; the declaration counts by its name, since `.abcd/config/` is abcd's own. A file that cannot be read that way is not counted. The result is a yes or no per path: every word printed comes from abcd's constants.

**The words of the gap.** They name the files found and give the steps in the intent's order. Three things need care, because abcd cannot see the state they describe:

- Where the workflow is among the files, say that it rewrites an update only while its app and owner are set up, and otherwise fails. Do not claim that it has rewritten one.
- Say that an update can be merged as it is once the repository's own checks allow it. A check that needs an Actions secret fails on dependabot's own event.
- GitHub does not show a secret's value again, so the steps cannot rely on the owner reading the app's id from it. Tell the owner to look in the repository's list of installed apps for the one that was set up for this, with permission to write contents. Where that app also serves another job here and keeps its access, deleting the secrets and then the files is what ends the rewriting.

`abcd ahoy --show gaps` prints a gap's title and fix hint only, so the title names what was found and the fix hint carries the files and the steps; a terminal reader must get both without `--json`.

**The scaffold's report.** Where the declaration exists, the report carries one line saying that the old workflow is no longer kept current and pointing to `abcd ahoy`. In JSON it is a note in the report's own text, and no field is named after the retired option.

**The force-push test.** The list of pushes is derived from the source, not written by hand, so a new push is judged as soon as it is added: every string slice or call in non-test Go under `internal/` that composes a `git push`, and every embedded or laid workflow, script and hook. It refuses `--force`, `-f`, `--force-if-includes`, `--mirror`, a refspec opening with `+`, and a lease on a push that is not a deletion. The two sweeps' leased deletions must be found by it and must pass. A second assertion covers forge calls that update a ref: none asks for force. The fixtures of the old files are skipped by their path.

**Retired names.** `abcd launch reland` and `--dependency-reauthor` join `banned_tokens` in `.abcd/record-lint.json`, with an allowed context for passages that tell the history and for the gap itself (principle: retire the name).

**The records.** The change resolves iss-2612230851104775, iss-2612162322554242 and iss-2611220956420939, and the open issue on that workflow's forced push, filed on 24 December in a change of its own. Before writing any code, the builder finds that issue in `open/` and gives it and this intent their links to each other. iss-2612021307194985 is narrowed to the reservation sweep's app. Shipped itd-2609221842494980 is amended to cite its reversal. Invariant 20 drops its sentence that nothing enforces the rule yet and names the test that does.

**Limits kept from adr-2612241036388772.** abcd's own gate still refuses the bot on a workflow file, so a pinned-action bump in this repository is landed by a person. That is not changed here.

## Footprint

- packages: internal/core/launch/reland, internal/core/launch/scaffold, internal/core/ahoy, internal/core/surface, internal/core/guard, internal/core/releasedigest, internal/surface/cli, commands, docs/reference/cli, .abcd/development/release, .abcd/development/brief/02-constraints, .abcd/development/brief/04-surfaces, .abcd/record-lint.json, .abcd/README.md, ACKNOWLEDGEMENTS.md, .github/workflows/reservation-sweep.yml
- tests: the scaffold plans and writes no dependency-update file with or without the declaration, has no dependency_reauthor field, and points to ahoy where the declaration exists; launch reland and the flag answer as unknown; the gap on copies of the workflow, script and declaration a released abcd laid, for each file alone and all together, with the steps in order in text and in JSON; no gap for an unrelated file of the same name, a link, a pipe, a directory or an oversized file; hostile file content never printed; ahoy install, --yes included, changes no such file, asks no approval, counts nothing as remaining and leaves the gap reported; the check reauthor never proposed, required or listed with any file at that path; the board has no bumps line and no dependency_bumps field; no push abcd composes or lays can rewrite a ref, a seeded forced push is caught, and both sweeps keep their lease; no forge call updates a ref with force; the retired names are refused by record-lint outside their allowed context

## Steps

_No steps listed: the spec is built as one step._
