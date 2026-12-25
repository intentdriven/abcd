---
schema_version: 1
id: "iss-2612240932311737"
slug: "in-a-repository-whose-release-workflow"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/scaffold/templates/release.yml.tmpl"
remedy: "Publish step: where no asset has a file's name, accept an asset that no other file claims and that has the file's digest, and print both names; keep the checks of state, digest and count. Count step: count visible files only, as the upload does; refuse two files of one name and a name with `#`, naming them. Do not refuse names GitHub changes. Test, failing first: a name with a space, a lone `.gitkeep`, two equal names, a `#`."
---

In a repository whose release workflow `abcd launch scaffold` wrote, some file names in `dist/` stop the release after its tag is made. GitHub renames an uploaded file whose name holds special characters, such as the spaces in `My App Setup.exe`. The publish step looks for the old name and refuses, without saying that the name was changed. Two files of one name in different folders cannot both be uploaded, and `gh` cuts a name at a `#`. A `dist/` that holds only a hidden file, such as a committed `dist/.gitkeep`, counts as filled, but the upload step leaves hidden files out and fails. The build job runs after the tag job, so in each case the version has a tag and no published Release until the workflow is changed; a repaired build reaches only the next version. Read in the template and in public documentation; not tried.
