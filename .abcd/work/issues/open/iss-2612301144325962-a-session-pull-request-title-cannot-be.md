---
schema_version: 1
id: "iss-2612301144325962"
slug: "a-session-pull-request-title-cannot-be"
severity: "minor"
related_intents: [itd-2612301143198696]
category: "ux"
source: "user-observation"
found_during: "first use of a live session on v0.19.3, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/web/session.js"
remedy: "let the sender edit the title on the Send screen, filled in with the present headline, with a test"
---

The title of the pull request cannot be changed before sending. A session sends its commit and pull request under the fixed headline Edit the brief in a live session (internal/surface/session/web/session.js, COMMIT_HEADLINE), and the Send screen has no field for it.
