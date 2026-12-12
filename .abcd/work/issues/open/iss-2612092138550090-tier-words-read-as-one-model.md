---
schema_version: 1
id: "iss-2612092138550090"
slug: "tier-words-read-as-one-model"
severity: "minor"
category: "inconsistency"
source: "plan-review"
found_during: "planning itd-2612092118041024, 2026-12-09"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/samemodel.go"
remedy: "Read a closed list of each vendor's tier words (OpenAI's astra, sol, terra and luna; Gemini's carbon, neon and hydrogen; pro, flash and flash-lite) as part of the model name, so two tiers of one generation are other models while a qualifier such as mini, thinking or latest still is not. That fix stands alone. Add the OpenAI and Gemini rows, marked untested until a runner of that vendor is exercised, only once the vendor table of itd-2612092118041024's step 3 (internal/core/implement/loop/vendors.go) is on the default branch; a fix that lands before it resolves this issue with the tier words, files the rows as their own issue, and repoints to that new issue each line of the intent that names this one for the rows (its first scope condition, its Decisions note on dcn-2612092117521242, What's Out of Scope and the Decomposition row) and the decomposition-calibration note's row. A row added for another vendor seeds no retired bundled id: the intent keys that seed on a class's route being the bundled Anthropic alias for the class (the anthropic row's, from step 3), never on a bundled map layer alone."
---

The model comparison reads the tiers of one OpenAI or Gemini generation as one model: gpt-6.2-astra and gpt-6.2-sol, or gemini-4-carbon and gemini-4-neon, share a family and a version, and the word that tells them apart is read as a qualifier, so OtherModel says they are the same. A class map that points research, top and default at one generation of either vendor therefore gives a lane no reviewer other than its writer, and every review round hands back stuck. It fails safe, since no lane is reviewed by its own writer, but it is why the first per-vendor alias table of itd-2612092118041024 ships Anthropic's row alone (models listed on the vendors' model pages on 2026-12-09).
