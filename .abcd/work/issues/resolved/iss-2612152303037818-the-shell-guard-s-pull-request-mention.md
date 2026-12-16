---
schema_version: 1
id: "iss-2612152303037818"
slug: "the-shell-guard-s-pull-request-mention"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/forge.go"
remedy: "When only a title is opaque and a body read whole names an id it does not declare, warn naming the id and the declaration line to add, keeping the block for texts read whole; a test posts a substituted title with such a body and expects the warning"
resolution: "The guard warns on an undeclared issue id in a body read whole beside a hidden title"
impact: fix
resolved_by:
  commit: "3a12bd203d"
---

The shell guard's pull-request mention check (forge-text-mention) stays silent on a gh pr create whose title is a command substitution, even when it read the body file whole: forgeMentions in internal/core/guard/forge.go judges nothing once any text is opaque, since the unread part might carry the declaration. On 14 December pull request 2134 was posted that way, with a body whose Refs line had prose after the id; the guard allowed it, the disclosure check on the same body had run, and the hosted attribution check then refused RS004, so the armed pull request sat outside the merge queue for about thirty-four hours until the body was corrected. A title is one line and the gate wants a declaration on a line of its own, so a title that declares the very id a body names is unlikely.
