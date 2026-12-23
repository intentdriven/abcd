---
schema_version: 1
id: "iss-2612230851076274"
slug: "in-a-live-brief-session-a-member-s-edits"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/web/session.js"
remedy: "On the first sync after a rejoin, send again this page's own updates that the replay did not contain, merged, in messages each under the relay's limit. Do not resend what the replay held, since the relay's log is bounded. Refuse an oversized paste, or split it into several edits. Test: lose one update of page A, rejoin, type again, and page B shows both. No test runs the page's script today, so the change needs one that does."
resolution: "The session page keeps its own updates until a replay shows the relay holds them, and on a new connection sends the rest, merged, in messages under the relay's limit. The editor refuses a paste, drop or replacement too large for one message. A test runs the page's send and receive code under node."
impact: fix
resolved_by:
  commit: "889b46a68a"
---

In a live brief session, a member's edits in flight when the connection drops are never sent again, and that page's later edits stop appearing for everyone else. The member still sees Connected and their own text. In session.js an update written to a socket that still reads open is kept only for rate limit resends, and becomeMember sends only the outbox on rejoin. The relay replays its log and asks for nothing, so other pages hold the later updates as pending. The member's page keeps all its text until reloaded, so a pull request made from it is complete; one made from another member's page leaves the edits out. After a reload new edits show, but the earlier ones are then missing from that page too. The connection has to end: a short interruption it survives loses nothing. A paste over the relay's message limit leads to the same state, though that is rare for a brief. A script modelling the page's send logic and the relay log showed this; it was not run against real pages.
