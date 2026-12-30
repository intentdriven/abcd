---
schema_version: 1
id: "iss-2612301144213102"
slug: "session-setup-names-the-github-app-field"
severity: "nitpick"
related_intents: [itd-2612301143198696]
category: "ux"
source: "user-observation"
found_during: "first use of a live session on v0.19.3, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/session.go"
remedy: "read the field name on the live GitHub App settings page, use that name in setup, blueprint and the how-to, and give the other name once beside it"
---

Setup names the GitHub App field Callback URL only. abcd session setup and session blueprint tell the person to list the relay address as a Callback URL (internal/surface/cli/session.go; docs/how-to/run-a-brief-session-relay.md); only cloud sessions meet this. The GitHub changelog of 14 August 2026 calls such addresses redirect URIs, names an Add redirect URI button in its part on OAuth apps and sets wildcard matching for each redirect URI of OAuth apps and GitHub Apps (https://github.blog/changelog/2026-08-14-multiple-redirect-uris-and-token-refresh-for-oauth-apps/), while the GitHub App documentation, read on 30 December 2026, still says Callback URL (https://docs.github.com/en/apps/creating-github-apps/registering-a-github-app/about-the-user-authorization-callback-url). Reported and not confirmed here: the settings page of a GitHub App now says Redirect URI; that page needs a sign-in and was not opened.
