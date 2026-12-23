---
release: v0.18.2
previous_release: v0.18.1
date: 2026-12-22
intents: [itd-2611141610192096, itd-2611141610201875, itd-2611251834407931]
audited: [itd-2611141610192096, itd-2611141610201875]
unaudited: [itd-2611251834407931]
audit_receipts: [rcp-764082425a2b, rcp-f2d7fb6ae00c]
---

# Retrospective for v0.18.2

What v0.18.2 shipped is in [its changelog section](../../../../CHANGELOG.md#0182---2026-12-06). Each intent's audit notes stay on the intent and are linked here, not repeated.

| Intent | Impact | Audit notes |
|---|---|---|
| [itd-2611141610192096](../../intents/shipped/itd-2611141610192096-a-drive-s-terminal-output-reads-at-a.md) A drive's terminal output reads at a glance | additive | [audit notes](../../intents/shipped/itd-2611141610192096-a-drive-s-terminal-output-reads-at-a.md#audit-notes) |
| [itd-2611141610201875](../../intents/shipped/itd-2611141610201875-a-drive-keeps-its-own-pull-requests-and.md) A drive keeps its own pull requests and its own checkout moving | additive | [audit notes](../../intents/shipped/itd-2611141610201875-a-drive-keeps-its-own-pull-requests-and.md#audit-notes) |
| [itd-2611251834407931](../../intents/shipped/itd-2611251834407931-keep-every-abcd-copy-current.md) Every copy of abcd on a computer is known and compared, with the step that mends each | additive | none written |

## What went well

Three intents shipped, and the two that were audited came back with no criterion NOT_MET: the drive's terminal output (itd-2611141610192096) and the drive keeping its own pull requests and checkout moving (itd-2611141610201875) met five criteria between them and met three more with concerns. The release-gate reviews read an exact export of the frozen base 9a23e22b4 and found stale claims before the roll rather than after it: the launch verb still described ship as pinning the archive, and a help line, a wiring comment and several brief chapters were out of step with the code, all fixed on the release branch (31107d21c, 81abf6d46, 0e48daf65, dc3735f01, f43159e98). The docs fidelity review promoted the head with four omissions and no false statement (dcn-2612062044325349). The release preflight caught one failing test after the roll, the dev-polarity test the launch pin change had left behind, and it was fixed in the cut branch (ca054fd77) before anything landed. The cut used two pieces of work it shipped: launch pin moved the marketplace entry to v0.18.2 only once the release served its archive (iss-2612040956085416), so plugin updates never pointed at a missing archive, and the post-cut leftover bundle landed the next morning with four issues fixed and the rest deferred by decision, as the morning report of 7 Dec records.

## What could improve

Most important first. The two semantic release receipts were assembled by a hand-written script from the reviewers' returns, the manifest hash and each finding's disposition, and then carried forward by hand three times as commits landed after them (bd95a5664, bd3607393, 3e9b3284d). The receipts were assembled by hand at every cut, from v0.14.2 through v0.18.3 and again at v0.19.0, and only at v0.19.0 was the gap captured (iss-2612130843500460), so it cost every one of those cuts before abcd gained a verb that writes the receipts. The launch pin change did not update the dev-polarity test that reads the committed catalog, so the release preflight failed on it after the roll (ca054fd77), and the fix opened a narrow window that the release-pair security note deferred to the leftover bundle (dcn-2612062232589705). Several findings left the cut: four brief omissions, each judged to complete a true chapter rather than block the cut (dcn-2612062044325349), the land warning and board halves of the cut-blocker notice, scoped to the smallest slice by the person's ruling (dcn-2612061002521046, later captured as iss-2612070350136273), and a test nit, deferred under token budget pressure (dcn-2612061724299393). One of the three intents, every copy of abcd on a computer being known and compared (itd-2611251834407931), shipped with no audit, and the audits of the two audited recorded ten diverged and four missing gaps. Two intents targeted at the release did not ship (itd-2612041215520761, itd-2612041215537886). The cut was not timed, so the seed has no cut timing, and the retrospective was not written at the cut, staying owed for fifteen days. From the commits, the release-gate fixes began at 21:04 UTC on 6 Dec, the roll was at 21:45, the release pull request merged at 00:17 on 7 Dec and the release published at 03:06. The release run passed only on its second attempt, after a transient download failure on one macOS shard, and the receipt carries took three commits that a tool would not have needed.

## Lessons learned

- When a cut needs a hand-written script, capture the gap that same day: the receipts were built by hand at every cut from v0.14.2 to v0.19.0 before an issue named them.
- Record release receipts after the last content commit, or let the tool carry them, since every commit after the receipts costs a carry commit.
- A change that alters what the committed tree looks like at a release, such as when the catalog pin moves, updates the tests that read that tree in the same change.
- Scope an expensive review to what changed since its last full run, and say so in a decision that names the run it stands on (dcn-2612062051519365).
- A code fix after a full review pair needs a full pair again, and so does a decision record, because a delta review covers docs paths only.
- A pull request body that names issue ids needs Resolves or Refs lines for each.
- Time every cut and write its retrospective as the cut's last step, while the record is fresh.

## Decisions made

The technical facilitator drafted this retrospective on auto on 22 Dec 2026 from the cut's records, without the product thinker's interview, and the product thinker may rewrite any section (dcn-2612201912253070). The brief and surface cross-check ran the full tier on the 24 brief chapters changed since v0.18.1 and let the 26 unchanged chapters stand on v0.18.1's full run, because the manifest and prompt were unchanged and token budget was the constraint (dcn-2612062051519365). The four brief omissions the docs fidelity review named were deferred to the post-cut leftover bundle, since each made a true chapter more complete and none blocked the cut (dcn-2612062044325349). The release-pair security note on the dev-polarity test was deferred to the same bundle, with a pin-state record written by launch pin as the remedy to weigh before the next cut (dcn-2612062232589705). The design that crystallised is that launch ship no longer pins the archive and launch pin moves the catalog only once the release serves it, so a rolled release branch carries the previous release's pin and the tests accept it (iss-2612040956085416, ca054fd77). The cut-blocker notice shipped as its capture and launch dry-run halves only (dcn-2612061002521046), and the new merge check runs only in the full preflight rule (dcn-2612060946475605). On the product thinker's earlier ruling, a branch that conflicted with main in fourteen paths left the cut rather than be merged that night (dcn-2612060710461945). This retrospective proceeds past the two targeted intents that did not ship, on auto as dcn-2612201912253070 rules; the v0.19.0 retrospective proceeded past the same pair on the person's approval.

## Metrics

- Intents shipped: 3 (2 with audit notes, 1 without)
- Audit verdicts: MET 5 · MET_WITH_CONCERNS 3 · NOT_MET 0 · INCONCLUSIVE 0
- Gap audit: honoured 14 · diverged 10 · missing 4
- Released: v0.18.2 on 2026-12-07; the previous release, v0.18.1, on 2026-12-04
