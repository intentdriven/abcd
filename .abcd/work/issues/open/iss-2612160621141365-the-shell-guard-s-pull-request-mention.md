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
remedy: "keep the directory a cd earlier in an and-chain enters for a command substitution inside a later command of that chain, since the substitution runs only once the cd has succeeded and in that directory; TestForgeMentionCdBeforeASubstitutionLeavesTheBodyUnread then flips to expect the mention warn"
---

The shell guard loses the working directory a cd has entered when a later command chained to it with && holds a command substitution. A line such as cd into the checkout, then gh pr create with a title given as a substitution and a body file named by a relative path, has its body file reported unread (forge-text-unread), so the mention warning added for iss-2612152303037818 never sees the body. The substitution runs as part of the later command, after the cd has succeeded and in the directory it entered, so the directory is known. Without the cd, the same command resolves a relative body file against the hook's own working directory and the warning fires, and with the cd but a variable title in place of the substitution the file is read too; only the pairing of an earlier cd and a substitution loses it. TestForgeMentionCdBeforeASubstitutionLeavesTheBodyUnread pins the current behaviour.
