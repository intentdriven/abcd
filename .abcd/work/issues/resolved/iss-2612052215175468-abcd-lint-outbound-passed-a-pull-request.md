---
schema_version: 1
id: "iss-2612052215175468"
slug: "abcd-lint-outbound-passed-a-pull-request"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "coordinating the 5 December release cut"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/lint_outbound.go"
remedy: "Have abcd lint outbound on a pull-request body (and the forge-text-outbound guard on gh pr create and gh pr edit) run RS004's pull-request form, and warn on an HTML comment in a pull-request body, since the gates read what the rendered page hides."
resolution: "abcd lint outbound --label pr-body now runs RS004's pull-request form through issuemention (the guard's forge-text-mention already did for gh pr create and edit) and warns of an HTML comment outside a fenced block; the guard warns of one too, as forge-text-comment"
impact: fix
---

abcd lint outbound passed a pull-request body that CI's attribution job then refused under RS004. The body ended in an HTML comment holding notes for the lander, invisible on the rendered pull request, that named an issue id without a Resolves or other declaration line. The outbound lint checks for session URLs, tool footers and quoted people but not the issue-resolution rules, although check-issue-resolution.sh already has a pr form for RS004; so the refusal arrived after the pull request was public and its checks had run, and the fix was an edit to a public body.
