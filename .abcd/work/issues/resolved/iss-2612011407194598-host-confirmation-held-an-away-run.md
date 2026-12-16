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
resolution: "The guard refuses held shapes when unattended (merged with #2134) and abcd agents held reports a sub-agent call held past its limit, naming the agent and the command, with a watch mode for the dispatching session"
impact: additive
resolved_by:
  commit: "9c0133cdc0"
---

During the away-mode surge on 2026-12-01, one builder sub-agent's shell command waited 3 h 29 min (10:35 to 14:03 UTC) for the person to confirm it, and the lane stood still meanwhile. The command was a measurement loop run through bash -c: it set IFS=: and looped over $PATH, and its word list held the word rm beside command substitutions. It finished in 0.6 s once confirmed. The host recorded the confirmation as a safety check that permission bypass does not waive (reason safetyCheck, circuit breaker dangerousRemoval, granted once by the person). abcd's guard saw the command first and only warned (execute-string-uninspectable, a non-blocking exit), so nothing told the agent to rewrite it, and nothing told the orchestrating session that a sub-agent was waiting on a person who was away: its progress line read the same for three and a half hours. An away or autonomous run needs both halves: a command the host will hold for a person is refused back to the agent with its safe form while no person is there to answer, and a tool call waiting on a confirmation is noticed and reported to the orchestrator.

## Deferral 2026-12-01

Deferred past v0.17.1: dcn-2612011538384580: the fix changes what the guard refuses while the away mode holds and needs a security review and a corpus run, which cannot finish safely before the cut; the lane brief forbids the held command shapes meanwhile

## Recurrence 2026-12-13, and the pattern across four holds

On 2026-12-13 a reviewer sub-agent's shell command waited 9 h 38 min (21:53 to 07:31 UTC) for the person to confirm it, during an unattended run, and the review it owed held a release fix's landing meanwhile. The command was none of the shapes this record's remedy lists: it wrote a makefile with printf (a body holding a make $(shell …) call and $${…}), then ran make on it twice, once with an environment assignment in front. abcd's guard judged it allow, so the question came from the host's own checks, which permission bypass does not waive.

A scan of three weeks of session transcripts on this machine found four such holds of more than three hours (26 Nov, 406 min; 1 Dec, 209 min; 3 Dec, 289 min; 13 Dec, 578 min). All four were in sub-agents, and every one was a long compound command that built something inline: a loop deleting a path made from variables, a bash -c payload, a python heredoc editing a file with escaped backslashes, and the printf-built makefile. The next day the orchestrating session's own command was held the same way while recording this: a quoted heredoc appending prose to this record, whose text held $( and $${ beside a word about deleting. The host's own words named the trigger: it could not be sure it read the command the way the shell would, so it could not rule out a dangerous removal. The trigger is therefore shell text the host cannot parse with certainty, whatever the command does, and it reaches the main session as well as sub-agents. The same prompt showed the host now blocking a held request on its own after about two minutes in an unattended session, which turns a future hold into a refusal the agent sees rather than a stall; the watcher below still matters where that timeout is absent. A list of forbidden shapes trails the next shape, and the safe form is the plain one: write prose and files with the file-editing tools, never through a heredoc or printf in a shell command. What all four holds share is detectable: a foreground shell call cannot run past the tool's ten-minute limit, so a call with no result twelve minutes after it was made never started and is waiting on a person.

So the remedy grows a second half: in an unattended run, whatever runs the agents (the drive for its lanes, and any orchestrating session) watches each agent's transcript for a foreground call older than the tool's limit with no result, and on finding one stops that agent and starts the step again with a brief that names the held command and asks for it as separate plain commands, logging the hold. The guard half stays as written, to catch the known shapes before they are asked.

## Observations 2026-12-14

| Date | Who was held | For | Command shape | How it ended |
|---|---|---|---|---|
| 2026-12-14 | the main session | about 2 min | a quoted here-document appending prose holding substitution characters, beside a commit | the person confirmed it |
| 2026-12-14 | a reviewer sub-agent | 14 min | a read-only git grep whose double-quoted pattern was two dollar signs and a brace | a transcript watcher (a foreground call past 12 min with no result) flagged it; the agent was stopped and the review restarted |

The second hold came from a brief whose shell rules named the dollar-paren and backtick shapes but left out the dollar-dollar-brace one: the brief text, not the agent, was the gap. The watcher prototype caught it at the threshold it was set to, which is the first observation of the detection half working. The guard half on branch heldguard-1214 adds this shape.
