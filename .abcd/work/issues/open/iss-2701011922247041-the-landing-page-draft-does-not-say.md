---
schema_version: 1
id: "iss-2701011922247041"
slug: "the-landing-page-draft-does-not-say"
severity: "minor"
category: "documentation"
source: "plan-review"
found_during: "review of the draft for landing-page material, 1 January 2027"
origin: researcher-authored
production_mode: hand-written
found_at: ".abcd/development/intents/drafts/itd-2701011529397548-a-project-keeps-the-material-for-its.md"
remedy: "Let the artefact declaration list the file names the build produces, {version} allowed, and have the preview compare with that list; where there is none, it says the names were not checked and calls none of them current or out of date."
---

The landing-page draft does not say where a release preview learns an app file name

The draft itd-2701011529397548 has the preview hold each name in `downloads` against the files a release carries. For an app in a managed repository abcd has no such list at preview time: the scaffolded build job is left empty for the project to fill, the release takes its files from the `dist/` folder only once that job has run, and the artefact declaration names no released file. A criterion of the draft and an example in its press release both rest on the list. Planning has to decide where the names come from before a build has run, and what the preview says when it cannot know them.
