---
schema_version: 1
id: "iss-2612160621141365"
slug: "the-shell-guard-s-pull-request-mention"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "guardmention-1216 build"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/forge.go"
remedy: "resolve a relative body-file path against the hook's known working directory even when another argument is opaque, keeping the unread verdict only when the directory itself is unknown; a test posts a substituted title with a relative body file naming an undeclared id and expects the warning"
---

The shell guard's pull-request mention check never sees a body file named by a relative path when the same command also carries a command substitution, as in a gh pr create whose title is a substitution and whose body file is a repo-relative path: the guard treats the working directory as unknown for such a line, reports the body unread (forge-text-unread), and so the mention warning added for iss-2612152303037818 cannot fire there; reported by the builder of that fix and not yet reproduced by hand.
