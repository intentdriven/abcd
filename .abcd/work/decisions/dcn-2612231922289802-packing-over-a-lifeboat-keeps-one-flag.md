---
id: dcn-2612231922289802
slug: packing-over-a-lifeboat-keeps-one-flag
date: 2026-12-23
door: two-way
risk: low
reverse: "Bring back the other flag from pull request 2219's commits, which stay in the history."
files: ["internal/core/lifeboat/pack.go", "internal/surface/cli/cli.go"]
on_auto: true
---
2026-12-23 — Packing over a lifeboat keeps one flag, --replace, and not the second one, --confirm, that pull request 2219 brings for the same issue (iss-2611040555097951). Two branches answered that issue in the same week without knowing of each other. --replace stays because it names each file or folder it would remove, judges the old lifeboat again once it is moved aside, and also asks before replacing another repository's lifeboat; --confirm covers only the output of the later steps. The bundle that lands before the next release takes the other branch's commits in by a merge and removes its flag there, so no release carries both; whatever that branch catches and ours does not is carried over with its test.
