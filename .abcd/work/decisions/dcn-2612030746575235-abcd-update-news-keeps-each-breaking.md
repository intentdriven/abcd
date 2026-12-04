---
id: dcn-2612030746575235
slug: abcd-update-news-keeps-each-breaking
date: 2026-12-03
---
2026-12-03 — abcd update news keeps each breaking change's person-facing action and its check in a table inside internal/core/afterupdate, keyed by the sorted record ids the digest entry cites as breaking, rather than adding fields to the release digest: the digest schema and launch ship stay as they are while a release cut waits on iss-2612021704499060, and a test holds every breaking entry of the embedded digest to an action, so a cut that adds a breaking entry adds its action in the same change.
