---
schema_version: 1
id: "iss-2612230546232364"
slug: "unquoted-expansion-with-operator-unread"
severity: "nitpick"
category: "bug"
source: "review-followup"
found_during: "run-2612230527413256"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/outbound_hook.go"
remedy: "Widen the braced alternative in outboundHookRunsCheckRe to any braced expansion (\\$\\{[^}\\n]*\\}), flip the table case that pins the operator form, and drop the comment sentence about operators"
resolution: "An unquoted braced expansion with an operator standing as the command word in front of lint outbound is now read as running the check, as the quoted spelling already was; one that nests another braced expansion is still not read. The reading does not know command position, so text that is not a command can still read as running the check."
impact: fix
resolved_by:
  commit: "732e50ae802d74afd80939808c5e48edd88c15d1"
---

A commit-msg hook that runs the check as an unquoted braced expansion with an operator, such as ${ABCD_BIN:-abcd} lint outbound "$1", is read as not running it, although the quoted spelling "${ABCD_BIN:-abcd}" lint outbound "$1" is read as running it. A repository that opted in then sees the outbound.hook_foreign note from abcd ahoy, saying the outbound check does not run on this path, which is false. At 535abc1479, temporary table cases in TestAForeignHookThatRunsTheCheckIsNotReported showed the note raised for the unquoted spelling and not raised for the quoted one. The plain ${name} form is iss-2610152204590878; the change being made for it accepts only that plain form and pins the operator form as not matching, so this case remains after it lands.

## Grounds

- pursued: a commit-msg hook that runs an unquoted braced expansion with an operator, nesting no other, at the start of a line or after a separator the pattern lists, in front of lint outbound draws no not-wired note; such a hook still drawing it would show it wrong, while a command begun any other way, inside backticks for one, is not claimed
