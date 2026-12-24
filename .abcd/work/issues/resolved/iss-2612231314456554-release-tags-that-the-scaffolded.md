---
schema_version: 1
id: "iss-2612231314456554"
slug: "release-tags-that-the-scaffolded"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/scaffold/templates/release.yml.tmpl"
remedy: "Change the template line to `-m \"<% if .Abcd %>abcd <% end %>$TAG\"`; abcd's own workflow stays byte for byte the same. A repository already scaffolded gets the change on its next `abcd launch scaffold --confirm`. Test: add `abcd $TAG` to the forbidden words of `TestBareRenderOmitsAbcdMachinery`, and check the gate rendering the same way."
resolution: "A managed repository release tag now carries the tag name alone; the rendering test forbids the old message in both managed workflows."
impact: fix
resolved_by:
  commit: "0da386255e"
---

Release tags that the scaffolded workflow makes in another project carry the message `abcd vX.Y.Z`, so each release of that project is labelled as one of abcd. In `internal/core/launch/scaffold/templates/release.yml.tmpl` the tag job runs `git tag -a "$TAG" -m "abcd $TAG"` outside the parts rendered for abcd alone, so every managed repository gets it. A tag's message cannot be changed without making the tag again. abcd does not read it and the Release's title is the tag alone, so few people see it. It happens at every release the workflow tags. Older than the commits of 7 to 20 December; out since v0.4.1 for a plugin, v0.11.1 otherwise. Read in the code; no test was run.
