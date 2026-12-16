---
schema_version: 1
id: "iss-2612160624094300"
slug: "the-shell-guard-s-forge-checks-may-miss"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "guardmention-1216 security review"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/forge.go"
remedy: "treat an unquoted expansion on a gh pr or gh issue line as possibly carrying a text flag, so the line's texts count as opaque (body and title) unless the expansion's position rules that out, with a test that posts a trailing unquoted variable and expects the unread verdict"
---

The shell guard's forge checks may miss text posted through an unquoted variable on a gh pr create line: a bare word such as a trailing unquoted variable whose head is not a text flag is not marked as possibly hiding text by forgeValues in internal/core/guard/forge.go, yet the shell can split it into a flag and a file, such as a body-file flag naming another file, so the guard judges only the visible body while gh posts the other, and the mention, disclosure and outbound checks never see what is posted. Found in review of guardmention-1216 and not yet reproduced; it predates that branch. abcd added this gap: the guard states a check it does not fully perform, so it is abcd's to fix; the only input is the agent's own command line, and on a pull request the hosted checks judge the title and body again after the push, so it is an open bug, not a private advisory.
