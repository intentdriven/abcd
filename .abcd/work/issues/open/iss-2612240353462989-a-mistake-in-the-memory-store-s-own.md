---
schema_version: 1
id: "iss-2612240353462989"
slug: "a-mistake-in-the-memory-store-s-own"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/memory/coverage.go"
remedy: "Keep the built-in limits for a missing file and as the fall-back. In the whole-store part of `abcd library lint`, add one warning for each value that cannot be used (file unreadable, wrong type, not above 0, a fraction above 1), naming the key and the limit used instead; the exit code stays 0. Do not read 2 as per cent. Say in the memory chapter that the values are fractions. Tests, failing first: broken JSON, \"0.02\" and 2 each give the warning; a missing file and 1 give none."
---

A mistake in the memory store's own quotation limits is not reported, and other limits apply. A team may set its own quotation limits under `quotation_budget` in `.abcd/memory/config.json`. When that file does not parse, or a value has the wrong type, such as "0.02" in quotes, `abcd library lint` uses the built-in limits and says nothing. A page that quotes 4 % of a source then passes, though the team wanted at most 2 %. The names end in `_pct`, but the values are fractions, which no page says. Whoever writes 2 for two per cent gets a limit of 200 %, which never applies; in `cumulative_block_pct` that switches off the only quotation limit that can fail the lint. The coverage index does record the limits in force, but the lint's answer does not mention the mistake. Few repositories will have set these limits. Read in the code; no test was run. Since v0.1.0.
