---
schema_version: 1
id: "iss-2612231240421984"
slug: "abcd-experiment-can-spend-a-whole-run-s"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/matrix/declaredcheck.go"
remedy: "Run the check once on a copy of the frozen commit, with the environment and time limit a try's check gets, after the yes, before StartExperiment records the run, leaving a no or Ctrl-C no run to resume, as dcn-2612231231276096 decides. The plan states the check's 30-minute limit (hiddenRunDeadline); show a line while it runs; correct \"The run then needs nothing more typed\" in commands/experiment.md and record it in itd-2612141509467149 under \"Changes since the approval\". If it passes, go on. If not, show its status and last screened lines, say that the copy has no .git, no installed packages and only a short list of variables, and ask whether to go on, with no as the answer Enter gives; a no launches and spends nothing. On the end screen, print the reasons of failed tries as for the other kinds, and name where each check's output is kept. Say in commands/experiment.md what the copy lacks, and that a passing first run does not prove tries can pass. Build this together with iss-2612231233302222 and iss-2612231233322258. Test, failing first: in internal/core/matrix, a check that exits 1 on the frozen commit starts no runner and records no spending unless the person says yes."
resolution: "After the yes and before the run is recorded, the check is run once on the frozen commit, only where it scores at least one task, in a fresh copy with a try's environment and time limit. A failure shows its status and last screened lines, says what the copy lacks, and asks whether to go on, Enter meaning no, with nothing recorded or paid. The Check row and a running line say it can take up to 30 minutes, the end screen gives each failed try's reason and names where the check's output is kept, and the intent's changes since the approval record it."
impact: fix
resolved_by:
  commit: "f7c4dc5062"
---

abcd experiment can spend a whole run's money and then show every model at 0 passed because the repository's check could never pass where abcd runs it. Before the yes, abcd only looks up that the check's program exists (checkStarts in declaredcheck.go); nothing runs the check on the starting commit. Each try is checked in a copy with no .git, only a short list of environment variables, and nothing that is installed only in the person's checkout. So a check that already fails at that commit, calls git, needs installed packages or needs a variable such as DATABASE_URL marks a changed try as failed unless the try happens to repair the cause. These failures count in the pass rate and the reviewer is paid to review those tries. The end screen gives reasons for tries not run, set aside or not reviewed, but none for failed ones. The check's output is kept in the run's check-output folder, which no screen or command page names. Read in the code; nothing was run. It arrived in the reviewed commits and is in no release yet.
