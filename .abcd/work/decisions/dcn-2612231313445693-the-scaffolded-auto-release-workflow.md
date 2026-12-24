---
id: dcn-2612231313445693
slug: the-scaffolded-auto-release-workflow
date: 2026-12-23
on_auto: true
---
2026-12-23 — The scaffolded auto-release workflow reads the changelog at the commit that brought it onto the default branch along the first-parent line (the merge, for a pull request), not at whichever commit last added the file. Ground: with the plainer search, a branch adopting the workflow that was cut before the default branch dated a heading does not hold that heading, so the merge would publish the old version. Cost: a version heading that arrives in the same pull request as the workflow is not released, merged or squashed; the next dated heading is. A rebase merge lands each commit on its own, so there only a heading in or before the commit that added the workflow is held. At that commit any dated spelling of the version counts, so reformatting an old changelog releases nothing.
