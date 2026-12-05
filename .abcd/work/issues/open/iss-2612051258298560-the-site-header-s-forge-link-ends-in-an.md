---
schema_version: 1
id: "iss-2612051258298560"
slug: "the-site-header-s-forge-link-ends-in-an"
severity: "nitpick"
category: "ux"
source: "review-followup"
found_during: "fog-site-notes-1205 landing review"
origin: researcher-authored
production_mode: hand-written
found_at: "site-src/site.css"
remedy: "Give the header's forge link a title attribute carrying its full label, escaped as the brand and date titles are, and keep the arrow outside the clipped text so it always shows."
---

The site header's forge link ends in an arrow inside its ellipsised text, so a long forge label cuts off the arrow with the label, and the full label cannot be read because the link carries no title attribute.
