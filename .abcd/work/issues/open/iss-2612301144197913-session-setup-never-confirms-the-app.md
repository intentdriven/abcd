---
schema_version: 1
id: "iss-2612301144197913"
slug: "session-setup-never-confirms-the-app"
severity: "minor"
related_intents: [itd-2612301143198696]
category: "ux"
source: "user-observation"
found_during: "first use of a live session on v0.19.3, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/session.go"
remedy: "check what can be checked and print each result: ask GitHub for a sign-in code with the public client id to learn whether Device Flow is on; abcd keeps no app key, so check the installation with the token of the first member who signs in, or say plainly that it was not checked"
---

Setup never checks that the GitHub App was installed or that Device Flow was ticked. abcd session setup prints both as steps and ends, and neither it nor session start reports afterwards whether either was done (internal/surface/cli/session.go). Where Device Flow is off, GitHub answers device_flow_disabled to the request for a sign-in code (https://docs.github.com/en/apps/oauth-apps/building-oauth-apps/authorizing-oauth-apps, read 30 December 2026), and the page then says that sign-in is not set up (session.js), so the person learns of it only when someone tries to sign in.
