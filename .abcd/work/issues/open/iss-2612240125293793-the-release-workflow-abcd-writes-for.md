---
schema_version: 1
id: "iss-2612240125293793"
slug: "the-release-workflow-abcd-writes-for"
severity: "nitpick"
category: "documentation"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/scaffold/templates/auto-release.yml.tmpl"
remedy: "Keep the line and change the words for other projects: it hands the repository's and the organisation's secrets on to the release workflow; as written, that workflow uses none of them; a build added there may need one; the auditor's mark stands for that reason. Do not remove the line: a build that uses a secret would then get an empty one, with no error. Test: the file for another project keeps the line, names no `site.yml` and does not say which secrets exist; abcd's own copy stays the same."
---

The release workflow abcd writes for another project says that the project has no secrets of its own. `abcd launch scaffold` writes `auto-release.yml` into a project. Its last line, `secrets: inherit`, hands the project's secrets on to the release workflow it calls, and a mark beside it tells the workflow auditor zizmor not to report that. The comment above gives as a reason that `this repository holds no repository-scoped and no organisation secret of its own`. That describes abcd's repository. abcd did not look whether it is true of the project, and for one with an npm token it is false. The comment also names a `site.yml`, a test and an issue that only abcd's repository has. Every project has received this text since v0.6.6 (`internal/core/launch/scaffold/templates/auto-release.yml.tmpl`, lines 310 to 328). No secret is exposed, because the called workflow, as abcd writes it, uses only GitHub's own token. But the comment misleads people about their own secrets. Read in the template, not rendered.
