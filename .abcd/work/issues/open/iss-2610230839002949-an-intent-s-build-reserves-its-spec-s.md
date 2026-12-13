---
schema_version: 1
id: "iss-2610230839002949"
slug: "an-intent-s-build-reserves-its-spec-s"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/implement/loop/reservation.go"
remedy: "Add the per-repository setting dcn-2611012049050703 rules and dcn-2612081002097783 restates, read where the build reserves (internal/core/implement/loop/reservation.go), with two values: narrow the reservation as each step lands to the files the steps not yet landed still name, so a later step's files are never unreserved mid-run, which those two decisions name the default; or reserve only the steps in flight, the rule main already builds (dcn-2611201503122480). A repository that leaves the setting unset then gets the default, not the in-flight rule a build uses today, and the change says so. Test: a run with two steps, in a repository set to each value, reserves after its first step lands what that value names, watched fail first."
---

An intent's build reserves its spec's whole Footprint packages line once, for every lane of the run, and never reads a step's own packages line, so the reservation cannot start at the first step's files and widen step by step. Building that needs a reservation per open lane (the union of the steps in flight, since steps marked needs: none run beside each other), a widening act as each lane opens (a reserve with the union and the tip's term, as widenReservation already does, since claim.Request.Narrow refuses to widen), and a narrowing as each step lands. That is more than the directory-warning fix for iss-2610230016544142 could carry, so it is filed on its own.

2026-11-09 and 2026-11-10: seen again in the autonomous run of 7 Nov. On 9 Nov at 08:27 a build of itd-2610240922461281 was refused at its reservation because the spec's footprint names the whole internal/core/implement/loop package and another holder had reserved one test file in it; by 12:27 that one-file hold, renewed twice at the same stage, had blocked the whole-package footprint for four hours, and the step's own files were reserved by hand instead. Later on 9 Nov two lanes of one run blocked each other because the checklist spec names the whole internal/surface/cli package, and one lane was narrowed to its step under a hand reservation. On 10 Nov at 12:23 a one-package step collided with lanes in other packages for the same reason.

Carried over from iss-2611032348360959 when it was closed as a duplicate: the first sighting came on 2026-11-03. run-2611031640393520's footprint named the whole internal/core/lint directory, a cloud session held one file in it (internal/core/lint/prosecitations.go), and the run's renewal was refused although the lane changed none of that session's files. The duplicate's remedy has each lane reserve its own step's paths, with a test that holds one file of a directory and renews a sibling lane that changes none of it; that is the in-flight rule this record's remedy offers, and the test belongs with it.

Checked again on 2026-12-13: main already builds the in-flight rule, as dcn-2611201503122480 records (20 Nov). A build's start reserves the spec step it opens next, the reservation widens to each later step's packages as that step's lane opens, and once a step lands the next renewal narrows it to what the steps still in flight need (internal/core/implement/loop/reservation.go and narrow.go). So the first paragraph's account of one whole-footprint reservation, and the in-flight rule its remedy offered, describe what main replaced. That decision built the in-flight rule as the only behaviour, reads no per-repository setting, and leaves offering the other rule as one open here; dcn-2612081002097783 (8 Dec) keeps the issue open as build work needing no ruling, with narrowing to the steps not yet landed as the default. What is left is the setting and that default.
