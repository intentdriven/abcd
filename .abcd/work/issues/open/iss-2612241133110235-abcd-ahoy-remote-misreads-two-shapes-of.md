---
schema_version: 1
id: "iss-2612241133110235"
slug: "abcd-ahoy-remote-misreads-two-shapes-of"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the no-history-rewriting mirror, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/remote_baseline.go"
remedy: "Give refCovered its own matcher that follows fnmatch with the path flag, as GitHub documents for rulesets (https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/creating-rulesets-for-a-repository): '**/' matches zero or more whole levels, a trailing '**' matches within one level, '*' and '?' never match a slash. Leave the CODEOWNERS match on its own function. Table test: refs/tags/**/* covers v1.0.0 and a/b; refs/tags/** covers v1.0.0 and not a/b; refs/** covers neither."
---

abcd ahoy remote misreads two shapes of ruleset ref pattern, so its audit can call a protected release tag unprotected, or an unprotected one protected. GitHub matches these patterns with fnmatch and its path flag: a leading or inner '**/' stands for zero or more levels, and a trailing '**' for one level. refGlob in internal/core/ahoy/remote_baseline.go turns every '**' into any run of characters. So a tag ruleset that includes refs/tags/**/* covers refs/tags/v1.0.0 on GitHub and is skipped by the audit, which then reports the protection as missing; and one that includes refs/** is counted as covering that tag, which GitHub does not do. Confirmed on 24 December 2026 by running the function's rule on both patterns, and by reading the rules GitHub lists for this repository's own branches: abcd-reserved/** applies one level down and not two, and dependabot/**/* applies at one level and at more. The same function matches CODEOWNERS paths, which follow other rules, so the two uses need separate matchers.
