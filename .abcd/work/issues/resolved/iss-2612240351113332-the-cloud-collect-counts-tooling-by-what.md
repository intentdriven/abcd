---
schema_version: 1
id: "iss-2612240351113332"
slug: "the-cloud-collect-counts-tooling-by-what"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "scripts/cloud/collect.sh"
remedy: "Count `vendor`, `scripts` and the named folders under `.abcd/` by their own name as well, every hidden name at the top but `.abcd/`, a `.gitattributes` in any folder, and the relay's setting. Say the same in the script's comment, its refusal, the spec and `.abcd/work/publish-surface.txt`, with a test for each name."
resolution: "scripts/cloud/collect.sh counts those entries by their own name and hidden files at the top as tooling, and the relay's setting; its comment, its refusal, the spec and .abcd/work/publish-surface.txt say the same, with a test for each name."
impact: internal
---

The cloud collect counts tooling by what is below a folder, not by the folder's own name. `scripts/cloud/collect.sh` asks for `--allow-tooling-changes` when the collected work changes the build and gate machinery, and tells that by path. The rule covered what lies below `vendor/` and below a hidden folder at the top. It did not cover an entry with that name itself, nor a hidden file at the top. Such work was collected without the flag; the path was still in the diffstat printed before the preflight. The script is of use only in a checkout of abcd. The rule and what it promises are abcd's own, so abcd corrects it. Read in the code; the patterns alone were tried with made-up names.
