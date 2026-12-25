---
schema_version: 1
id: "iss-2612231709194980"
slug: "a-person-who-gives-abcd-disembark-review"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/synthesis_review.go"
remedy: "The seal first: when it does not hold, put the core's `fnd-manifest` finding first (a model finding with that id gives way), store `MAJOR_RETHINK`, name the model's own verdict in that finding, and show the seal in the printed result. Then compare `manifest_sha256` when the answer carries it, and require it once the agent's prompt asks for it, raising the prompt's version in the same change. The refusal names the lifeboat the answer was written for and says to run the reviewer again; it never prints a hash to paste. Test, seen failing first: a changed lifeboat with an answer of `SHIP` is stored as `MAJOR_RETHINK`; one answer passed for a second lifeboat is refused."
---

A person who gives `abcd disembark review` a model's answer can get `SHIP` for a lifeboat whose files no longer match their seal, and an answer written for one lifeboat can be stored as the review of another. `PlanReview` checks the seal, but only the run without a model lets that change the verdict. With an answer, the model's verdict stands, and only the two stored review files say that the seal failed; the printed and `--json` results do not. The answer's `manifest_sha256` is never compared: the hash of the lifeboat named on the command line is stamped on, and `agents/lifeboat-reviewer.md` asks the model to leave it out. A changed file is enough for the first fault; the second needs a saved answer passed again. `abcd embark` checks the seal itself. Since v0.2.0. Read in the code; no test was run.
