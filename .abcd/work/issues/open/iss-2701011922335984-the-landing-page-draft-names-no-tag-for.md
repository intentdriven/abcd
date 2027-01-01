---
schema_version: 1
id: "iss-2701011922335984"
slug: "the-landing-page-draft-names-no-tag-for"
severity: "nitpick"
category: "documentation"
source: "plan-review"
found_during: "review of the draft for landing-page material, 1 January 2027"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/drafts/itd-2701011529397548-a-project-keeps-the-material-for-its.md"
remedy: "Have lint fill in the fixed sample v0.0.0, which needs no release, and have the release preview judge the name again with the real tag."
---

The landing-page draft names no tag for lint to put in place of {version}

A criterion of itd-2701011529397548 has `abcd lint` judge a download file name with `{version}` filled in, and only the criterion about the release preview says which tag that is, so a project with no release yet gives lint nothing to fill in. Every tag the scaffolded release workflow accepts (a v, three numbers and an optional suffix) leads to the same verdict on which characters the name holds. The draft does not say so, nor what holds for a project that tags in another way.
