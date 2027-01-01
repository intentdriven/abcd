---
schema_version: 1
id: "iss-2612311753271218"
slug: "sending-one-passage-from-a-live-session"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/session/web/session.js"
remedy: "Compare the passage's place (baseStart and baseEnd) as well as its text, and where the chosen one is gone say that the passage has changed since the panel showed it. Test: with two identical long changes only the chosen one is sent; put the chosen one back and nothing is sent."
---

Sending one passage from a live session can put a passage nobody chose in the pull request. In issues mode, openPullRequest finds the chosen passage again by path, old text and new text alone, not by its place. Two identical changes too long for a link are therefore both sent; and where the chosen one was put back after the panel was drawn, the other is sent in its stead. The pull request opens at once, though its body lists what it holds.
