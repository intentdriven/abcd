---
schema_version: 1
id: "iss-2612311744474462"
slug: "the-local-site-check-says-it-rendered"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reading of the default branch on 31 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Drop `and docs` from the closing line, let the lint's note through, and correct both comments to say the render runs before publication. Test: the target's output names the unjudged docs links and does not claim the docs rendered."
---

`make site-render` builds no docs tree, yet ends by saying that the record and docs render and pass the site gates. `lint site` then leaves the links under /docs/ unjudged and prints a note saying so, which the target sends to /dev/null, so a broken redirect into the docs passes the local check and fails first in the site workflow. Two comments also give the wrong order of publishing and checking: the Makefile's above the target and ci.yml's beside its copy of the gates call the site job post-publish and say a failure comes after the binaries ship, while site.yml renders while the Release is still a draft and a failed render leaves it unpublished.
