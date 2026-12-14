---
release: v0.19.0
previous_release: v0.18.3
date: 2026-12-13
intents: [itd-2610240823055889, itd-2612081243126597]
audited: []
unaudited: [itd-2610240823055889, itd-2612081243126597]
audit_receipts: []
---

# Retrospective for v0.19.0

What v0.19.0 shipped is in [its changelog section](../../../../CHANGELOG.md#0190---2026-12-13). Each intent's audit notes stay on the intent and are linked here, not repeated.

| Intent | Impact | Audit notes |
|---|---|---|
| [itd-2610240823055889](../../intents/shipped/itd-2610240823055889-a-person-sets-abcd-up-in-a-repository-in.md) Setting abcd up is short, plain, and finishes | breaking | none written |
| [itd-2612081243126597](../../intents/shipped/itd-2612081243126597-a-person-whose-organisation-hands-out.md) abcd calls Gemini on Vertex AI with a Vertex key | additive | none written |

## What went well

The cut ran start to finish without the person, on their standing instruction of 12 Dec, and the two accounts coordinated it through notes in the shared folder: the other account said when its work was done, asked for a hold when it found a regression, and released the hold when the person chose to tag at the current main. The review gates found real problems before the tag rather than after: the docs fidelity, docs-currency and brief cross-check passes found 30 stale statements, all fixed and delta-reviewed before the roll, and the first preflight caught a breaking setup change with no update-news action, which was fixed with a test before anything was pushed. Fresh Sonnet review pairs approved the release head with nitpicks only, the macOS gate passed on the tag, and v0.19.0 published at 11:14 UTC, about five and a half hours after the cut began.

## What could improve

Most important first. The update-news check for a breaking change ran only in the hour-long preflight after the roll, so the roll was undone and redone and preflight run twice (iss-2612130843481342). The docs reviews ran only on cut day, so their 30 findings cost two fix rounds of about 90 minutes inside the cut (iss-2612130843507901). The two semantic receipts were assembled by hand and rebuilt after each re-roll (iss-2612130843500460). Two accounts picked the same branch name for different work, caught only by reading the other's note (iss-2612130851385684). land asked for the review pair only after it had pushed (iss-2612130843513687). A timing test flaked on a slow macOS runner on main (iss-2612130829585719). No retrospective had been written since v0.12.0 (iss-2612130843545293).

The cut took about five and a half hours from start to publish. The longest waits were the release PR's own CI, the merge queue and the release run, about 2 hours 40 minutes together, and the passing preflight of 68 minutes; the late update-news check added a failed 24-minute preflight, a re-roll and that second full preflight.

## Lessons learned

- Run every check a cut can fail on before the roll, not after it: a check that only the full preflight runs turns a small gap into a re-roll and another hour.
- Keep the docs reviews running against main between cuts, so cut day fixes only the delta.
- Let abcd mint branch and worktree names; a topic and a date are not unique once two accounts work at once.
- Check a record's claims against the code before its first review: an open issue gets no delta review, so each rewording costs a full pair.
- A peer's late alarm about a regression is worth a hold; settle it in the shared note and let the person rule when the cost of waiting is hours.
- Write the retrospective as the last step of every cut, while the runbook is fresh.

## Decisions made

The person chose to tag v0.19.0 at the current main and ship the venv regression fix in a follow-up release that the other account cuts, rather than hold the tag for it. The brief cross-check scope for this cut was recorded as dcn-2612130609166206. The breaking setup change gained an update-news action that flags per-category approval ids in automation files, matching any approve id other than plan. The release PR landed as a merge commit so the semantic receipts named in the roll survive on main. Every lesson above was filed as its own issue, and the other account took all eight for the follow-up release.

## Metrics

- Intents shipped: 2 (0 with audit notes, 2 without)
- Audit verdicts: MET 0 · MET_WITH_CONCERNS 0 · NOT_MET 0 · INCONCLUSIVE 0
- Gap audit: honoured 0 · diverged 0 · missing 0
- Released: v0.19.0 on 2026-12-13; the previous release, v0.18.3, on 2026-12-11
