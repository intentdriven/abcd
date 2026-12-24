---
schema_version: 1
id: "iss-2612232322461494"
slug: "in-a-project-set-up-by-abcd-ahoy-install"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cite.go"
remedy: "When the rule is off, let `refresh` and `confirm` end with one line: recorded, but this project's documentation check does not use it, with the setting that turns it on. Say the same in `commands/docs.md`. Where nothing is cited, say that only addresses in footnotes count. Record an address that could not be looked up for want of a network as not checked, not as broken. Leave the seeded settings as they are."
---

In a project set up by `abcd ahoy install`, bare `abcd docs` offers `abcd docs cite refresh` as its first step. The refresh names an address BROKEN and writes `.abcd/citations-baseline.json`. `commands/docs.md` says that the gate will block on it. It does not: `abcd lint docs` then reports no finding, because the settings that setup writes (`internal/core/ahoy/defaults/docs-lint.json`) do not hold the rule `citation_baseline`, and nothing says so. With the rule added by hand the check blocks as described. Also, only an address in a footnote counts as a citation, by decision (dcn-2607270000000007). The refresh says `0 cited` over a README with an ordinary link, and `abcd docs cite confirm` calls that address `not cited anywhere`; neither mentions footnotes. Seeded this way since v0.10.0. Seen in a small npm project without a network.
