---
id: dcn-2612060947270830
slug: abcd-lint-outbound-holds-a-pull-request
date: 2026-12-06
---
2026-12-06 — abcd lint outbound holds a pull-request body to RS004 only under --label pr-body, the label its own help names, and reports an HTML comment as a warning under a separate warnings field that never changes the exit code; the shell guard warns of one as forge-text-comment under outbound.forge alone. Grounds: the attribution gate calls the verb with its own label for commit messages and bodies and CI already runs RS004 itself, so no existing caller changes verdict; a comment is a hazard, not a breach, so it must not refuse. The guard already held gh pr create and edit to RS004 (forge-text-mention) where declare_mentions is set. Reverse by keying the RS004 half on a dedicated flag, or by counting warnings toward exit 1.
