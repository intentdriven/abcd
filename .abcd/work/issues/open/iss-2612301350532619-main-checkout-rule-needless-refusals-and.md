---
schema_version: 1
id: "iss-2612301350532619"
slug: "main-checkout-rule-needless-refusals-and"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "reviews of the main-checkout rule, 30 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "maincheckout.go line 139 in internal/core/guard"
remedy: "Keep the folder of a clone over the commands of a substitution or group and over an existing empty folder, or name the two-call way out in the refusal; correct the guide sentence on an allowed delete and add the drive exception to the hook help, then regenerate the reference page."
---

Four places where the main-checkout rule and its texts disagree with what a person or agent can expect. The rule comes with the itd-148 change.

1. A clone in the local tier stops counting as a repository of its own when anything that && does not join stands between the clone and what follows, the commands of a command substitution or of a bracketed group included. A clone and-chained to a commit in brackets, or to a commit whose message comes from a substitution, is refused as a commit on the main checkout (read from the code, not run; maincheckout.go line 139).

2. A clone into a folder of the tier that already exists and is empty is refused where the clone's output is piped, or where the commit stands on a later line or after a semicolon with -C naming that folder. A clone to a folder that is not there yet passes in every such form. commands/guard.md names the way out in two calls; the refusal does not.

3. commands/guard.md says that where git cannot answer in full, the call is denied on a drive's stage. A delete the person allowed once runs in a stage as well, with a note that the check was not made, so the sentence says more than the code does.

4. The help of abcd guard hook (internal/surface/cli/guard.go line 305, and the reference page made from it) says that nothing is refused where git cannot say, and leaves out that a drive's stage denies the call.
