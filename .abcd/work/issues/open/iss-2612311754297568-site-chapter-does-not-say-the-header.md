---
schema_version: 1
id: "iss-2612311754297568"
slug: "site-chapter-does-not-say-the-header"
severity: "nitpick"
category: "drift"
source: "agent-finding"
found_during: "the v0.19.4 release"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/brief/04-surfaces/22-site.md"
remedy: "Add the two files and what the header does with them to the chapter."
---

The brief's site chapter does not say that the page header picks up a logo. internal/core/site/compose.go:388-391 puts docs/assets/img/logo.png in the header, with logo-dark.png beside it for a dark page. .abcd/development/brief/04-surfaces/22-site.md names neither file.
