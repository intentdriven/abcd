---
schema_version: 1
id: "iss-2612241347196595"
slug: "the-drive-s-tests-read-the-session-s-own"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "a full preflight on a machine running several sessions, 2026-12-24"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_drive_test.go"
remedy: "newDriveWorld gives the tests a PATH of their own: a temporary folder holding the stand-ins and links to the tools the tests need, then the system's own folders, and nothing from the session's PATH. A test puts a changing folder first on the session's PATH and shows that the drive's readings do not see it. The product's check stays as it is, and no wrapper is removed from any PATH."
resolution: "The shared setup of the drive's tests now builds a PATH of its own: the stand-ins, links to git and go, and the system's folders, with nothing from the session's PATH. A new test rewrites a program in a folder first on the session's PATH and shows that the drive's reading does not see it; it failed before the change."
impact: internal
resolved_by:
  commit: "5f459c0ebfe16a16e55a157577fac16d51d00268"
---

the drive's tests read the session's own PATH, so a program rewritten there while they run fails them. newDriveWorld in internal/surface/cli/drain_drive_test.go puts its stand-in tools in front of the PATH the test process was given. A drive records the programs its preflight runs and every directory on that PATH, and does not go on when one of them changes. That is right for a drive, but it lets a test fail over a file it has nothing to do with. An agent host that puts an rm wrapper of its own first on PATH, and rewrites it whenever a session starts a command, does this every few seconds on a machine with several sessions. In a full preflight on 24 December 2026 it failed TestARefusedFirstMoveGoingBackLeavesTheAnswerToTheKeptCopy, TestAGoBackHandsOnAReadingItCouldNotCompare and TestAGoBackChecksTheKeptCopyDirectlyBeforeItStartsIt. Every other test on the same setup that compares two readings can fail the same way.
