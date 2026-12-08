---
schema_version: 1
id: "iss-2612051650026324"
slug: "in-a-source-checkout-of-abcd-every"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "coordinating tonight's cut"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/abcd.sh"
remedy: "Extend the dogfood opt-in so that, in a checkout the person has listed, the installed binary hands off to a build of the worktree it stands in, admitted only when the repository's root commit is abcd's and the person's own home file lists the checkout; scripts/abcd.sh then stays as a thin fallback for a machine with no installed binary."
---

In a source checkout of abcd every invocation must go through scripts/abcd.sh, because the installed binary is the last published release and is stale by construction there, sometimes giving a plausible wrong answer rather than a refusal. The dogfood opt-in only builds the default branch's reviewed tip, so a builder testing an unmerged verb on its own branch still needs the script, and an agent or person who types plain abcd gets the stale release.
