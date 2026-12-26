---
schema_version: 1
id: "iss-2612230853211192"
slug: "two-rule-domains-can-never-reach-an"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/rules/inject.go"
remedy: "Shorten or split the long rules so that each domain fits within InjectionBudgetBytes. Move the detail of LOAD's fourth rule to a page the rule names, one every managed repository can reach, keeping each constraint in the rule. Test: render each bundled domain and each domain of this repository alone, SHELL with the guard on, and fail when one is longer than the budget."
reported_in: ["https://github.com/intentdriven/abcd/issues/2140"]
---

Two rule domains can never reach an agent whole through the prompt hook, on any turn. The agent gets at most the first rule and a line naming abcd rules <DOMAIN>, and with too little room only the heading and that line, or nothing, so the later rules arrive only if it runs that command. LOAD, which comes with abcd, renders at 10,014 bytes, most of it one rule. CONCURRENCY, in abcd's own .abcd/rules.json, renders at 12,572. Everything the hook may send is 9,500 bytes (InjectionBudgetBytes in inject.go), so renderWithinBudget always chooses a short form. Shortening a domain on a crowded turn is by design (iss-2611041419354106); a domain that fits on no turn is not. ATTRIBUTION, about 9,000 bytes, fits only when nearly nothing else is sent, and while the person is away neither it nor GRILL fits. The sizes were rendered from the files. Related: iss-2612091915563299.

## Note, 25 December 2026

Also reported on 15 December 2026 in https://github.com/intentdriven/abcd/issues/2140. Please credit whoever reported this in the same change that fixes it.
