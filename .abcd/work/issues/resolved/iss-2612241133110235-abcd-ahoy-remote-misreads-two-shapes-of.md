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
remedy: "Give refCovered its own matcher that follows fnmatch with the path flag, as GitHub documents for rulesets (https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/creating-rulesets-for-a-repository): '**/' at the start or after a slash matches zero or more whole levels, any other '**' is a '*', a trailing one included, '*' and '?' never match a slash, and a set such as [0-9] matches one character. Leave the CODEOWNERS match on its own function. Table test: refs/tags/**/* covers v1.0.0 and a/b; refs/tags/** covers v1.0.0 and not a/b; refs/tags/v[0-9]* covers v1.0.0; refs/** covers neither; an exclude of refs/tags/**/* takes v1.0.0 out."
resolution: "The remote audit reads a ruleset's ref patterns with a matcher of its own that follows GitHub's rules: a '**' that is a whole level before a slash matches zero or more levels, any other '**' is a '*', and a set such as [0-9] matches one character. A pattern the audit does not read, because it is malformed, is over 1,024 bytes or uses syntax GitHub does not support, never counts as protection. CODEOWNERS paths keep their own matcher. A table test covers the remedy's cases."
impact: fix
resolved_by:
  commit: "499543e71d6be2a8b2f9975fc0976935d5478978"
---

abcd ahoy remote misreads some shapes of ruleset ref pattern, so its audit can call a protected release tag unprotected, or an unprotected one protected. GitHub matches these patterns with fnmatch and its path flag: a leading or inner '**/' stands for zero or more levels, and a trailing '**' for one level. refGlob in internal/core/ahoy/remote_baseline.go turns every '**' into any run of characters. So a tag ruleset that includes refs/tags/**/* covers refs/tags/v1.0.0 on GitHub and is skipped by the audit, which then reports the protection as missing; and one that includes refs/** is counted as covering that tag, which GitHub does not do. Excludes go through the same function, so they are misread the same way. A set in square brackets, which GitHub's page on rulesets says it supports (this was read there and not checked live), is read as plain text, so refs/tags/v[0-9]* is reported as covering nothing. The fault is abcd's own, in a report it makes, and it is public because it gives an attacker nothing that the ruleset and GitHub's documentation do not already show; the pattern abcd itself applies to release tags, refs/tags/v*, is read correctly. Confirmed on 24 December 2026 by running the function's rule on the two '**' patterns, and by reading the rules GitHub lists for this repository's own branches: abcd-reserved/** applies one level down and not two, and dependabot/**/* applies at one level and at more. The same function matches CODEOWNERS paths, which follow other rules, so the two uses need separate matchers.
