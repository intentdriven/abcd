---
schema_version: 1
id: "iss-2612260956346569"
slug: "decide-reviewed-prompt-hides-the-dcn"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "the person marking a decision reviewed, 26 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/decide_gap.go"
refines: [iss-2612162212260030]
remedy: "End both prompts with `dcn-` just ahead of the cursor so that only the digits are left to type, keep accepting a full id typed or pasted there, test three entries (digits alone, full id, wrong digits) and bring commands/decide.md into line."
---

Nothing at the prompt of `abcd decide --reviewed <dcn-id>` shows whether the `dcn-` prefix belongs to the answer. The line ends "type its id and press Enter: " and the cursor waits. On 26 December 2026 the person entered the digits alone. The check compares the whole id, so abcd wrote no mark and the command had to be started again. The refusal says only that the entry is not the id of the decision; the missing prefix goes unnamed. The prompt under `--keep` opens with other words and ends the same way. iss-2612162212260030 covers the wider burden of retyping a long id and proposes a short challenge. This record is the small repair that serves until that one is built.
