---
id: dcn-2611300259050312
slug: dry-run-required-stays-one-code-for-both
date: 2026-11-30
---
2026-11-30 — dry-run/required stays one code for both kinds of dry run (iss-2611281623098395 step 2): its explanation names the verbs whose dry run is --dry-run and those whose dry run is the run without --apply, its next command becomes the template abcd {command} <same-arguments-with-dry-run-or-without-apply>, and the refusal of an --apply verb names its exact dry run as typed. The reservation-sweep workflow runs reserve --sweep before reserve --sweep --apply, and the sweep abcd runs on its own after a landing or a drain stays ungated. Grounds: one rule and one remedy per the step-1 decision; a template naming --dry-run would send a migrate or sweep caller to a flag the verb lacks; the workflow runs the latest release, so it carries the dry run before a release with the gate reaches it, and an older release runs the dry run harmlessly; the automatic sweep has no person to read a preview, the same ground step 1 gave for in-process callers. Reverse: split the code in internal/core/refusal/codes_dryrun.go, or drop the dry-run line from .github/workflows/reservation-sweep.yml.
