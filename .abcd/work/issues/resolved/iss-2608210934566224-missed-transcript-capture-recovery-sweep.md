---
schema_version: 1
id: "iss-2608210934566224"
slug: "missed-transcript-capture-recovery-sweep"
severity: "major"
category: "future-work-seed"
source: "user-observation"
found_during: "plugin-update post-mortem 2026-08-21"
deferred_after: v0.11.1
deferral_reason: "The product thinker's ruling M7 of 2026-09-23: planned next cycle as its own intent. history staged lists ended transcripts not yet redacted, but nothing sees a session whose end hook never ran, which is this record's case. Owed: that intent's filing and interview, which opens on one question: does the recovery sweep report the ended-but-unsaved sessions it finds at the next start, or save them automatically?"
remedy: "Waits on the M7 planning interview (report the ended-but-unsaved sessions, or save them automatically): for either answer, have the session-start hook write a begun marker per session id into the history store and the session-end capture clear it once the staging contract succeeds, so the next start finds markers with no stored record whose transcript has not advanced across a re-check; if report, print one line naming them and the history capture command; if save, stage each through the existing capture path with an atomic per-session watermark. Prove it with a test that kills a session before its end hook and expects the next start to name, or stage, it."
resolution: "Each session start in a repository with a commit now leaves a marker naming the session, its transcript and the host processes it is open under, cleared once the end hook of the last of them stages the transcript. A later start stages the transcript of every marked session whose hosts have all ended, through the ordinary pending, placement and drain path, and says in one line how many were saved and how many could not be. A session is saved, not only reported, by the technical facilitator's ruling on auto, recorded as a decision."
impact: fix
---

Session-end transcript capture is best-effort and its loss is silent: a cancelled or killed SessionEnd hook (update-then-quit, crash, SIGKILL) leaves no trace that a session was never captured into the history store. Add a recovery sweep — at session start or in ahoy doctor — that compares harness transcripts against the history store index and reports (or captures) the gap, turning silent loss into a caught-on-next-start notice. abcd history capture already ingests retroactively.

Raised minor -> major on 2026-08-23. The sweep was seeded as a nicety against
rare events — update-then-quit, crash, SIGKILL. `iss-2608230817034768` shows the
loss is not rare but systematic: redaction cost rises at roughly 0.7 s per MB
against a shutdown budget somewhere near 1.5 s, so past a few MB loss is the
norm rather than a risk. Nine of this one repo's ended transcripts are already
absent from its store.

That also makes this the detector the capture fix has to land against, since no
fix to the budget can be watched fail without it — and the sweep is what would
pin the budget itself, which observational data cannot. Distinguishing "never
ended" from "ended and lost" is the whole difficulty: three of that repo's
apparent absences were simply sessions still running, and two more predate the
store's first record, which is exactly the ambiguity a sweep has to resolve
before it can report anything trustworthy.

Additional evidence (2026-08-26, second-harness adaptor lab, local tier): the
lab built and red-teamed a working sweep of exactly this shape against a host
with no session-end event — list the directory's sessions, skip live and
recent ones, export each finished session, hand it to `hook session-end`,
watermark per session id. Design points proven there that a native sweep
should reuse: a recency guard alone pins partial transcripts (an
idle-then-resumed session was exported mid-life and, staging being first-wins, its later
turns were never captured — an advancement re-check between listing and
staging fixed it); success must be keyed on the staging contract rather than
the hook's exit code, because `hook session-end` exits 0 on every path and
treating that as success watermarked failed stagings as captured, a silent
permanent loss (now iss-2608261550596333); watermark writes must be atomic,
since a torn state file reads as empty and mass re-exports the backlog; and
per-session failure isolation keeps one bad export from abandoning the batch.

## Deferral 2026-09-29

Deferred past v0.11.1: The product thinker's ruling M7 of 2026-09-23: planned next cycle as its own intent. history staged lists ended transcripts not yet redacted, but nothing sees a session whose end hook never ran, which is this record's case. Owed: that intent's filing and interview, which opens on one question: does the recovery sweep report the ended-but-unsaved sessions it finds at the next start, or save them automatically?

## Remedy grounds (2026-09-29)

- The harness's hooks reference (https://code.claude.com/docs/en/hooks, consulted 2026-09-29) says a session-end hook cannot block the exit and shares a 1.5-second budget, while the session-start hook receives the session id and transcript path, so a start-side marker (write-ahead) is the only point guaranteed to run; the lab's proven design points (advancement re-check, success keyed on staging, atomic watermarks, per-session isolation) are kept.
- Rejected: raising the end-hook budget, which only moves the transcript size at which loss begins (iss-2608230817034768).
