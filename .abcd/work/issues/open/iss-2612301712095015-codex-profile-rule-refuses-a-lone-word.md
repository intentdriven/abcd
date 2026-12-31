---
schema_version: 1
id: "iss-2612301712095015"
slug: "codex-profile-rule-refuses-a-lone-word"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "review of the Codex profile guard for itd-2612090324132384"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/codexprofile.go"
remedy: "Count every worktree a line changes into as a folder it works in, not the first one alone, and keep a folder reached by climbing marked as such after a later change into a variable's folder."
---

The Codex profile rule refuses ordinary work in two cases. After a line climbs back out of a worktree, a lone word such as `codex`, meant for the folder the line works in, is refused when a change into a variable's folder follows the climb, and when the worktree is not the first folder the line changes to.
