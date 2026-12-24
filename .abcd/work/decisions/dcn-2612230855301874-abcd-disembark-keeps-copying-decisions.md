---
id: dcn-2612230855301874
slug: abcd-disembark-keeps-copying-decisions
date: 2026-12-23
door: two-way
risk: low
reverse: "Skip ignored records in copyRecord and in the graveyard readers, list each as an omission, and carry them only with --include-ignored; correct commands/disembark.md."
on_auto: true
---
2026-12-23 — abcd disembark keeps copying decisions, issues, intents and specs into a lifeboat when git ignores them, and names and counts them so that the person sees it. It does not leave them out. Grounds: some repositories ignore their whole .abcd folder, and leaving ignored records out would by default give them a lifeboat with no records, which is the loss the command exists to prevent; the command page already promises the copy. One ignored record in a tracked folder is treated the same, because abcd cannot tell a record that was left out by mistake from one that was kept out on purpose, and the person who sees its name can. What is wrong is the silence, and the v0.6.7 changelog line that says the opposite. This settles the published advisory GHSA-2pc2-8vcx-j223 as a missing notice, not a missing exclusion.
