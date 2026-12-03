---
schema_version: 1
id: "iss-2612021307194985"
slug: "a-managed-repository-needs-a-github-app"
severity: "minor"
category: "process"
source: "user-observation"
found_during: "person interview on the spot-check ruleset, 2 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/ahoy.md"
remedy: "ahoy remote apply offers a guided step that creates one abcd App per repository through GitHub's App manifest flow: abcd hands GitHub a prefilled App description with the narrowest permissions both jobs need, the person clicks create and install, abcd exchanges the one-time code for the App id and key and stores the key straight into the repository's Actions secrets without writing it to disk, then writes the reserve branches' ruleset with that App as its only bypass (dcn-2612021307052202). Deploy keys and printed manual steps were rejected."
blocked_by: [iss-2612021256509107]
---

A managed repository needs a GitHub App for two jobs, the scheduled reservation sweep (it deletes spent reservation branches through the protecting ruleset's one bypass) and the dependency re-author workflow, and abcd gives no help creating it: in abcd's own repository both Apps were made by hand on GitHub's settings pages, and in any other repository the reserve branches' ruleset stays owed and the sweep cannot delete spent branches.
