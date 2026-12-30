---
schema_version: 1
id: "iss-2612301144238957"
slug: "the-send-back-choice-sits-in-invite-and"
severity: "minor"
related_intents: [itd-2612301143198696]
category: "ux"
source: "user-observation"
found_during: "first use of a live session on v0.19.3, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/web/session.js"
remedy: "move the choice into the Send screen, where the host, who alone may set it, picks and others read it, and keep End session apart from the sending controls"
---

The choice of how the work goes back reads as the way to send it. The list labelled When you are done, send the changes back as sits inside the Invite someone card, directly under the End session button (internal/surface/session/web/session.js, buildInviteBody). Choosing from it only records the form, one pull request or one issue for each change; nothing is sent. End session beside it asks for confirmation and then discards edits not yet sent. The same list also stands above Start the session on the start screen, as the session design of 16 October 2026 has it (spc-2610141709430146, itd-2610091016262335), so moving it changes that.
