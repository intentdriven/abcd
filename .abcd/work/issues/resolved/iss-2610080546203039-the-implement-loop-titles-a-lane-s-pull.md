---
schema_version: 1
id: "iss-2610080546203039"
slug: "the-implement-loop-titles-a-lane-s-pull"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "landing PR #865 overnight, 2026-10-08"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/land.go"
remedy: "Compose a lane's pull-request title as a conventional prefix with no scope and no record id (feat: or fix: from the record's kind, then the step or issue title with any ids taken out), and declare every record id the title or body names on its own Refs:, Resolves: or Delivers: line, so RS004 and the title rule pass with no edit by hand."
resolution: "A lane's pull request is titled with a conventional prefix, no scope and no record id (fix: or feat: from the record's kind, then the step or issue title with each id taken out or put as its family's noun, or a bundle's count and area), and its body declares on a Refs: line each issue the title or body names that no other line declares."
impact: fix
resolved_by:
  commit: "6a0027e5ad7c1b2fbb4f437fd1ba05a0f0f43eab"
---

The implement loop titles a lane's pull request from its issue's title; when that title names another record id, RS004 refuses the PR because no Refs line declares it (PR #865 named iss-2609261536147903 from its issue's title; fixed by hand by editing the body).

## Evidence 2026-10-11

A second occurrence: PR #947 (run-2610111820413440, iss-2610110359273529) quoted its issue's first line, which names iss-2610092011131598, into both the title and the body. The attribution job's RS004 step refused both ("the pull-request title names iss-2610092011131598 without declaring its relation to it", and the same for the body). It was fixed by hand: a `Refs: iss-2610092011131598` line added to the body, which clears the title mention too. Every lane whose issue text names another record will hit this until the landing writes the declarations itself.

## Evidence 2026-10-31

A third occurrence, on an intent lane this time. PR #1301 (run-2610310228179894, lane-1 of itd-2609201916151817) was opened with the title `build(itd-2609201916151817): …, step 11 of spc-2609202134338445`. land.go's title composer (about line 662) writes that shape for every intent lane. It breaks the title rule: a commit or pull-request title takes a conventional prefix with no scope (the COMMITTING rules, .github/CONTRIBUTING.md). The ids in it broke no rule: RS004 judges iss- ids only, and accepts a mention a Refs: line in the body declares. The title was rewritten by hand with `gh pr edit` to `feat: plan a draft unattended with build --auto-plan`.

## Evidence 2026-11-02

#1344, the landing of spc-2610142146250176's step 1 (run-2611012152474713), was titled from its step title, which names an issue: "… emits no Cloudflare files (resolves iss-2610142036270003), step 1 of spc-2610142146250176". The lane's receipt named no resolves, so the body carried no Resolves: or Refs: line for that issue, and the build session added a Refs: line to the body by hand before the pull request reached its record gate.
