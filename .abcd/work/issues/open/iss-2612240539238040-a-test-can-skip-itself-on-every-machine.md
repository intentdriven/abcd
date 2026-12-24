---
schema_version: 1
id: "iss-2612240539238040"
slug: "a-test-can-skip-itself-on-every-machine"
severity: "minor"
category: "tech-debt"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, eighth round"
origin: researcher-authored
production_mode: hand-written
found_at: "Makefile"
remedy: "Two steps. First, end a full run with the list of skipped tests and their reasons, on the Mac and on Linux. Then compare the two lists and fail when a test ran on neither. Compare them in the nightly hosted run, which tests on both systems. A helper skips only when the tool itself cannot be started; every other failure fails the test. A test gives the comparison one test skipped on both lists and sees it fail."
---

A test can skip itself on every machine while its package still reads as passed. A test of one of abcd's protections, on the default branch since 16 December 2026, never made a folder it needed; its helper took the missing folder for a missing git and skipped it. Every run since reported the package as passed, for eight days, until on 24 December someone read the third skip in a long log and expected two (about 15 minutes to find and repair). The protection held, but no test showed it. `go test` without `-v` prints no skip, so neither a full run nor the hosted run shows one. This repository's test files have 866 places that can skip (counted). Any project whose tests can skip has the same.
