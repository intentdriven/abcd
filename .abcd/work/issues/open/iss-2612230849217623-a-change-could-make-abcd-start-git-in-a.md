---
schema_version: 1
id: "iss-2612230849217623"
slug: "a-change-could-make-abcd-start-git-in-a"
severity: "minor"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/gitutil/heldlane_places_test.go"
remedy: "Have usesOf count the look only where the second name is not blank either. Say in the comment on takesTheLook that call order and use of the folder are for a reviewer to check. Add a held-lane behaviour test for identity.WriteLocal and the other listed places that write. Test: `root, _ =` without the error check in WriteLocal fails the audit and the new test, which requires gitutil.ErrLaneHeld."
---

A change could make abcd start git in a lane that a fenced launch holds, with the tests still passing. The behaviour works today; only the test is missing. TestEveryPlaceThatStartsGitOutsideThePackageIsListed says each listed place takes the held-lane look before it starts anything and keeps the folder the look answers with. usesOf only sees an assignment from the look whose first name is not blank. It does not check the error, the order or the use of the folder. So identity.WriteLocal could discard the error (`root, _ =`, without the check) and run git config, and nothing would fail: identity has no held-lane behaviour test, and neither has claim, which is listed the same way. No harm can come of it yet: no launch writes such a held .git file, and WriteLocal's one caller first asks identity.Outranking, which takes the look and returns its error. Found by reading.

Added 23 December 2026: the secret scanner's held-lane look (`newBase`) has no test either. No git starts without it; it keeps the scanner marked unavailable because the identity was not read. By reading, `abcd reading ingest` reaches it in a held lane, and without the look would lose its note that the redaction was weaker. In the same change, test that `scanner.New` in a held lane is unavailable, naming the fenced launch, starts no git, and is available after restore.
