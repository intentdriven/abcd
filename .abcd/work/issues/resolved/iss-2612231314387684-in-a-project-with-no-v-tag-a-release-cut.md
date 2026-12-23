---
schema_version: 1
id: "iss-2612231314387684"
slug: "in-a-project-with-no-v-tag-a-release-cut"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/changelog/derive.go"
remedy: "Change both refusal sentences, in `derive.go` and `guard.go`: tag the commit your last release was made from; if nothing has been released yet, tag the commit before your first finished record, for example `v0.0.0`, not the commit you are on, because what is finished before the tag is never listed. Add that pushing such a tag starts a release run where the tagged commit holds a release workflow that runs on tags. Where tags such as `1.4.0` exist, add that abcd reads only tags that start with `v`, and name the newest. Add the same two sentences to the ship section of `commands/launch.md`. Build it with iss-2611060809192132. Test: `Derive` in a repository with a shipped record and no tag says not to tag HEAD; with a tag `1.4.0` it names that tag."
resolution: "Both refusals that ask for a release tag now say which commit to tag, and name the newest tag spelt without the v where one exists. The launch command page says the same."
impact: fix
resolved_by:
  commit: "8e3e36f128"
---

In a project with no `v` tag, a release cut is refused with advice that, followed as written, leaves everything finished so far out of the changelog. `Derive` (`internal/core/changelog/derive.go`) says to tag the current release first, and `GuardSurface` (`guard.go`) says the same. A project making its first release has no current release, so a person would tag the commit they are on. `ShippedSince` then subtracts every record already finished at that tag, so no later cut lists them. A tag spelled `1.4.0` is not read either and gives the same words. No command page says which commit to tag. Today a second refusal follows in every repository but abcd's own (iss-2611060809192132), so the lost lines can be met only once that is fixed, but the wrong tag can be set now. Older than the commits of 7 to 20 December; out since v0.4.0. Read in the code; no test was run.
