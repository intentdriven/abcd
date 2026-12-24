---
schema_version: 1
id: "iss-2612232323016373"
slug: "each-page-that-abcd-site-build-writes"
severity: "minor"
category: "ux"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/site/compose.go"
remedy: "Serve the three font families from the site itself, once their licences are read, and take both hosts out of the content policy. Until then leave the links out of sites that abcd builds for other projects, where the system fonts already named take over. If the links stay, say so in `commands/site.md` and in what setup prints. Test: no page and no policy of a built site names a host other than the site's own and the repository's, apart from links to click."
---

Each page that `abcd site build` writes has a link to `fonts.googleapis.com` in its head (`internal/core/site/compose.go`, lines 309 to 311), and the content policy that abcd writes admits that host and `fonts.gstatic.com`. So the browser of every visitor asks a third party for the fonts as soon as a page opens, and that party sees the visitor's address. This holds for another project's site as well as for abcd's own. `abcd site setup`, `commands/site.md` and the site's settings say nothing about it, and there is no switch. A project that must name such services to its visitors, or may not use them, finds out by reading the page's source. The style sheet names a system font behind each of the three, so the pages can be read without them. Seen in 5 of 5 pages of a test site. Other projects have it since v0.11.1.
