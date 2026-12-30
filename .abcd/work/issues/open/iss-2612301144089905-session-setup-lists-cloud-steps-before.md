---
schema_version: 1
id: "iss-2612301144089905"
slug: "session-setup-lists-cloud-steps-before"
severity: "minor"
related_intents: [itd-2612301143198696]
category: "ux"
source: "user-observation"
found_during: "first use of a live session on v0.19.3, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/session.go"
remedy: "print the local steps first, ending with abcd session start, and the cloud steps after them under a heading that says only cloud sessions need them"
---

Setup for both kinds of session puts the cloud steps before the local start. abcd session setup with both, just after the app is created, prints seven numbered steps: install the app, tick Enable Device Flow, then four steps only the cloud needs (commit, push and deploy the blueprint; paste the client secret into Render; record the relay address; list its callback), and last, start a session with abcd session start (internal/surface/cli/session.go, the steps of session setup). A local session needs none of the four. With the app already recorded there is one step more. The open spec spc-2610230609005313 would shorten the cloud steps; it does not put the local ones first.
