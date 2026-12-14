---
schema_version: 1
id: "iss-2612011407194598"
slug: "host-confirmation-held-an-away-run"
severity: "major"
category: "bug"
source: "user-observation"
found_during: "surge run 2026-12-01, away mode"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/payload.go"
remedy: "While the away mode holds, or under any session whose person is away, the guard hook DENIES (not warns) a sh -c or bash -c payload it cannot read whole, and any command whose words name a delete (rm, rmdir, unlink, find -delete) beside a substitution, naming the spelled-out form; and the away stop hook or a sub-agent watcher reports a host tool call pending longer than its own timeout as waiting on a confirmation, naming the agent and the command"
deferred_after: v0.17.1
deferral_reason: "dcn-2612011538384580: the fix changes what the guard refuses while the away mode holds and needs a security review and a corpus run, which cannot finish safely before the cut; the lane brief forbids the held command shapes meanwhile"
---

During the away-mode surge on 2026-12-01, one builder sub-agent's shell command waited 3 h 29 min (10:35 to 14:03 UTC) for the person to confirm it, and the lane stood still meanwhile. The command was a measurement loop run through bash -c: it set IFS=: and looped over $PATH, and its word list held the word rm beside command substitutions. It finished in 0.6 s once confirmed. The host recorded the confirmation as a safety check that permission bypass does not waive (reason safetyCheck, circuit breaker dangerousRemoval, granted once by the person). abcd's guard saw the command first and only warned (execute-string-uninspectable, a non-blocking exit), so nothing told the agent to rewrite it, and nothing told the orchestrating session that a sub-agent was waiting on a person who was away: its progress line read the same for three and a half hours. An away or autonomous run needs both halves: a command the host will hold for a person is refused back to the agent with its safe form while no person is there to answer, and a tool call waiting on a confirmation is noticed and reported to the orchestrator.

## Deferral 2026-12-01

Deferred past v0.17.1: dcn-2612011538384580: the fix changes what the guard refuses while the away mode holds and needs a security review and a corpus run, which cannot finish safely before the cut; the lane brief forbids the held command shapes meanwhile

## Recurrence 2026-12-13, and the pattern across four holds

On 2026-12-13 a reviewer sub-agent's shell command waited 9 h 38 min (21:53 to 07:31 UTC) for the person to confirm it, during an unattended run, and the review it owed held a release fix's landing meanwhile. The command was none of the shapes this record's remedy lists: it wrote a makefile with printf (a body holding a make $(shell …) call and $${…}), then ran make on it twice, once with an environment assignment in front. abcd's guard judged it allow, so the question came from the host's own checks, which permission bypass does not waive.

A scan of three weeks of session transcripts on this machine found four such holds of more than three hours (26 Nov, 406 min; 1 Dec, 209 min; 3 Dec, 289 min; 13 Dec, 578 min). Every one was in a sub-agent, never in the session the person started, and every one was a long compound command that built something inline: a loop deleting a path made from variables, a bash -c payload, a python heredoc editing a file with escaped backslashes, and the printf-built makefile. A list of forbidden shapes therefore trails the next shape. What all four share is detectable: a foreground shell call cannot run past the tool's ten-minute limit, so a call with no result twelve minutes after it was made never started and is waiting on a person.

So the remedy grows a second half: in an unattended run, whatever runs the agents (the drive for its lanes, and any orchestrating session) watches each agent's transcript for a foreground call older than the tool's limit with no result, and on finding one stops that agent and starts the step again with a brief that names the held command and asks for it as separate plain commands, logging the hold. The guard half stays as written, to catch the known shapes before they are asked.
