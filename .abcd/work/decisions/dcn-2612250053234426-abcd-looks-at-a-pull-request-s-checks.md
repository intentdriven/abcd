---
id: dcn-2612250053234426
slug: abcd-looks-at-a-pull-request-s-checks
date: 2026-12-25
door: two-way
risk: low
reverse: "Remove the reading of the checks from abcd land and its --ignore-checks flag, so that land arms as before, and record a decision that supersedes this one"
files: ["internal/core/landing/land.go", "commands/land.md", ".abcd/work/issues/open/iss-2612231314447367-where-no-merge-queue-gates-the-default.md"]
on_auto: true
---
2026-12-25 — abcd looks at a pull request's checks before it arms a merge (iss-2612231314447367). What follows applies to every pull request that no required check is keeping back on the forge's side.

- The forge answers about a commit other than the one abcd means to arm: refused.
- The answer puts the pull request in conflict with its base: refused like any conflicting pull request, and `--ignore-checks` does not change that.
- The checks are unreadable: no arming. `abcd land` says what is missing. The build loop and the drain wait, and after that leave the pull request open and give that reason.
- A check has failed or timed out and the three minutes are over: no arming, and the check is named. The build loop and the drain keep the lane and do not close the pull request.
- A check is still running or has yet to start: `abcd land` names it and arms nothing. The build loop and the drain wait for it, for no longer than 30 minutes.
- Each check is done, as a pass, a skip or a neutral result, at least three minutes after the push: abcd arms.
- That same picture, or an empty list, before the three minutes are over: `abcd land` holds back and warns that more checks could still show up. The build loop and the drain wait.
- An empty list after the three minutes: abcd arms, and says it found no check.

Arming past a check is the person's choice alone. They make it with `abcd land --ignore-checks`, which covers that one run and lists by name every check it went past. An agent's session is refused the flag.

When does a required check keep a pull request back on the forge's side? Only while no review is outstanding and no reviewer has requested changes. Given that, either of two things is enough. One: a required check on the list is not passing, no later run of the same name (from any event) ended as passed, skipped or neutral, and the merge state is something other than `CLEAN`, `UNSTABLE` or `HAS_HOOKS`. Two: the merge state reads `BLOCKED` or `BEHIND` while a check that the base branch asks for, through its branch protection or one of its rulesets, has not appeared on the head. `BLOCKED` by itself proves nothing here, because conversations left unresolved, and other things unrelated to checks, produce it as well. A missing review does not count: if it did, giving the approval would be enough to merge over a failing check. When abcd arms because of such a hold, it lists by name the listed checks that have already failed and are not required, and also any required check that failed before a later run satisfied the forge.

Check suites count too. An unfinished one is treated as a running check if a workflow is behind it or it contains a check run; an app's suite with neither is ignored. A workflow whose suite ended badly without producing any check run is a failure.

abcd disregards a failed or cancelled run in one case only: the latest run with that check name, from the same workflow and event, succeeded and sits in a different and newer check suite. A skipped or neutral result replaces nothing. Neither does another job inside the same suite, or a run that some other event started: what a push run exercises is the unmerged branch, what a pull-request run exercises is the merge, and success in one tells nothing about the other. A person can rerun the failed one on the forge. A badly ended suite without check runs is disregarded only when the latest suite of that workflow and event is a newer one that succeeded. A disregarded run is neither a failure nor an outstanding required check. Where the newer run of that name was skipped or neutral, or succeeded under another event, the old failure is still a failure, although it no longer keeps the pull request back on the forge.

One read returns at most 100 checks. If there are more, abcd relies on what it got only when a required check is in it and the merge state reads `CLEAN` or `HAS_HOOKS`. It never relies on a list of check suites that was cut at 100. Where the list of checks was cut and a required check is in the part read, `abcd land` first suggests another run after the forge reports the pull request clean.

The three-minute wait is measured by setting the forge's timestamps against the local computer's clock.

Grounds: on a default branch without a merge queue, the forge client merges immediately anything that is able to merge. A check nobody marked as required could then still be running, or could fail, on code already merged, with the person having agreed to neither. A required check that keeps a pull request back already stops the forge from merging, so abcd has nothing to add in that case.

The rule does not cover these. A check that is not required, failing or running on a pull request that a required check already keeps back: that pull request merges as soon as the required checks pass. An arming redone after a release hold. The two things the queue watch does by itself without reading checks: it puts a pull request into the merge queue, and it arms one again. Whatever `abcd land` armed earlier and finds still standing. A check that goes bad only after a real arming. A pull request abcd adopted and a person then merges. A `gh pr merge` run by hand, which auto mode permits an agent.

Three rare holes also stay open. First, two open pull requests may share one commit, and the other one can produce the newer run that replaces a failed run of this one, although it tested a different base or different text; refusing a commit that several pull requests carry would close this but would halt stacks. Second, if a workflow is cancelled before the job that does the work starts, its list may hold nothing but skipped runs, and that looks like a pass. Third, past 100 checks, an old failure of a required check within the first 100 may be read as the forge keeping the pull request back, even though a later run outside those 100 satisfied it.

Still unverified: whether a push changes the `updatedAt` of a pull request; how the forge replies to a token without permission to read checks; which merge state shows behind a queue before any check has appeared; what the forge does where a queue requires no check; and, against a real pull request, how abcd reads a replaced run and a required check still absent from the head. Checks or suites that cannot be read arm nothing. The only exceptions are the person's `--ignore-checks` and the forge's own hold on a required check. An unreadable set of required checks never causes an arming that the list of checks alone would not have allowed.

The change that carries this record delivers the part in `abcd land`, with its note that says merged, armed or neither. Not in that part: the land fence on a lane that was left open, the build loop's wait and the drain's second look at open pull requests, which this record also covers.
