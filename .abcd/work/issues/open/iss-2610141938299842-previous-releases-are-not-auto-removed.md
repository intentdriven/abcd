---
schema_version: 1
id: "iss-2610141938299842"
slug: "previous-releases-are-not-auto-removed"
severity: "minor"
related_intents: [itd-2612131024461127]
category: "ux"
source: "user-observation"
found_during: "v0.14.1 release follow-up"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/launch/retention.go"
remedy: "Change the retention rule (brief launch chapter, draft itd-2612131024461127, which superseded itd-70, and ComputeRetention) to keep only the newest release before 1.0, and have the release workflow delete every earlier Release and its assets after the new one publishes, keeping tags and history, reporting what it removed."
---

Before 1.0 a release cut leaves every earlier release on offer: nothing removes the previous Releases and their downloads, and the recorded rule keeps the newest release of each version line rather than only the newest release. The product thinker ruled on 2026-10-14 that nothing older than the newest release is offered before 1.0, and the eight earlier Releases (v0.11.1 to v0.14.0) were deleted by hand that day, tags kept. iss-282 records the missing executor for the older newest-per-line rule.

Carried over from iss-2610160953014402 when it was closed as a duplicate: the hand deletions go on at every cut. The previous release was deleted by hand at the cut on 2026-10-15 (v0.14.1) and again on 2026-10-16 (v0.14.2, on the product thinker's ruling), while launch's retention plan still keeps the newest release of each minor line (v0.13.4, v0.14.2, v0.15.0 and the rest). The fix has the release run apply the plan itself once the new release publishes, deleting every earlier GitHub release and never its tag, so no cut deletes by hand. The newest-only rule it asks for is this record's, which dcn-2610140000000003 scopes to before 1.0.
