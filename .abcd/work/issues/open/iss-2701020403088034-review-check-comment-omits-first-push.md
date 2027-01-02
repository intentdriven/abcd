---
schema_version: 1
id: "iss-2701020403088034"
slug: "review-check-comment-omits-first-push"
severity: "nitpick"
category: "documentation"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landing/reviewfirst.go"
remedy: "Say in the heading comment that a first push of a branch with no pull request is asked for its review pair too, together with iss-2701011407012116."
---

The comment heading internal/core/landing/reviewfirst.go says the check holds up no landing that works without it. That is not so for a first push. In auto mode, with push and enqueue both on, a branch that has no pull request and no review receipt is refused before anything is pushed, where a landing used to push it and then stop to name the command that opens the pull request. commands/land.md states the real rule, so only the comment is wrong: a later reader of the code is misled about whom the check stops. iss-2701011407012116 corrects another sentence of the same comment.
