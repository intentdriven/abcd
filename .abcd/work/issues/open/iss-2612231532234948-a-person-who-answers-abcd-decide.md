---
schema_version: 1
id: "iss-2612231532234948"
slug: "a-person-who-answers-abcd-decide"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/decide_gap.go"
remedy: "Pass the decision to `keptSummary`. Where it has no `held_for`, add one warning worded to fit a ruling with nothing to undo, such as \"Anything already done on it is still in place\", with the record's reverse steps and files under it, or that the record names none. Make the recorded text inert. Use the same clause in the next move of `abcd <dcn-id>`, add one sentence to `commands/decide.md`, and one boolean to `--json`. No refusal and no automatic undo. Test, seen failing first: keep an unheld decision with reverse steps and a file; the end screen shows both."
---

A person who answers `abcd decide --reviewed <dcn-id> --keep` on a decision that was not held is told that the earlier rule stands, and not that what was done on the decision stays. `keptSummary` (`decide_gap.go`) is given only the id and the unfinished plans that cite it, so for one already built it names no further step. `abcd <dcn-id>` and the bare `abcd decide` say the same of the earlier rule. `--json` does carry the record's reverse steps and files, with nothing saying they are still owed. Keeping such a decision is chosen (dcn-2612162343149532). Nobody has answered keep yet: the four reviewed records were all accepted. Read in the code; no test was run.
