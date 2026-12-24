---
schema_version: 1
id: "iss-2612231851245433"
slug: "a-person-or-agent-who-runs-abcd-lint-in"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/repolint/rule_privacy.go"
remedy: "Share files among four workers, keeping each file's findings in order. Keep the optional gitleaks pass one at a time, in listing order, after the workers, because after its first failure no later file is given to it; its findings stay ahead of that file's others. A file no worker could read gives the same `not scanned` warning. No cheap whole-file first look: the rule also reads lines with percent signs and escapes undone, so it could miss a leak. Test, failing first: many small files, one with a finding, one unreadable; several are read at once and the output is unchanged."
---

A person or agent who runs `abcd lint` in a very large repository waits while nothing is shown. The privacy rule (`privacyHygiene.Eval`) reads and searches every tracked file one after another in one thread, leaving other cores idle. On an invented repository of 60,000 files a run took 16 seconds at load 14 and 34 at load 62, with 16 to 22 seconds of processor time; 800 files take 0.6 seconds. No hook, preflight or CI step runs bare `abcd lint`. Reading every tracked file is intended; only the waiting is at issue. The times were measured and the cause read in the code and in a sample of one run; no test was run. The silence is recorded in iss-2612161110146771.

Added 23 December 2026: on abcd's own tree (15,752 files, 2.09 million lines, 109 MB) one run takes about 42 seconds of processor time, about 20 microseconds a line, the same on 6 and on 20 December. Four workers shorten the wait, not that time. Second step: before each network pattern, look in each decoded spelling of the line, in lower case, for what the pattern cannot match without; send any line with a non-ASCII byte unfiltered. Test: both ways over the tree find the same. Gain not measured.

Added 24 December 2026, from a comparison of all the open records with each other: The privacy rule reads each line through scanner.DecodedViews, the decoder that iss-2612230914109568 makes cheaper. Build that first, at least the early return for a line with nothing to decode, then measure abcd lint again before the second step here. Sharing the files among four workers need not wait. Test: the findings are the same before and after.
