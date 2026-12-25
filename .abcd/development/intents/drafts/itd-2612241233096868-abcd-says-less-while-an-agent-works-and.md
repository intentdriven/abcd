---
id: itd-2612241233096868
slug: abcd-says-less-while-an-agent-works-and
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
refines: [itd-2611041531140641]
related_intents: [itd-2612241024469494]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# abcd says less while an agent works, and starts its builders lighter

## Press Release

> An agent abcd starts to build something now carries only the tools a build needs, and ends with one line that says what it wrote and where. The session that runs the builds keeps its room for deciding. While you are away it hears once what your absence means, not twice with every message. "I used to come back to a session that had filled up on its helpers' reports," said Maya, an autonomous-development practitioner. "Now it has read what it needed and is still going."

## Why This Matters

itd-2612241024469494 shortens the texts abcd sends an agent on how to work. A second read-only audit on 24 Dec 2026, checked afterwards by two reviewers who did not see each other's findings, looked at what is left. It counted sizes in the day's sessions of this repository and in 1,757 sub-agent transcripts of December. Three parts are planned here after the check, measured on the default branch at 363706adb7:

- **The closing replies of lane agents.** The loop reads what a lane's agent hands back from files. The agent then says much of it again as its last message, which lands in the session that runs the build: 2,900 bytes from an implementer, 1,500 to 1,800 from a reviewer and 2,000 from a fixer, about 3,900 tokens a lane, read again at every later step.
- **The implementer's tools.** On a host the loop's implementer starts as the host's general agent, with every tool, every connector and every skill listed. Its first call holds about 48,000 tokens, against about 28,000 for the reviewers abcd defines itself, and a lane's implementer makes about 104 calls. It also reads repository text while it holds web and connector tools the work does not need.
- **The lines beside each prompt.** While the facilitator is on auto, a 371-byte line goes with every prompt. While the person is away it says what the away block already says. A 562-byte line that a prompt reads as the person's own is sent whole each time: 75 of 127 sends followed another.

By the audit's figures as the two reviewers corrected them, the lines are worth about 85 tokens a prompt in a long session with the person away and about 20 with the person present. The first two parts save on each lane: about 3,900 tokens written into the running session, and about 2,000,000 tokens of repeated context for its implementer, most of it charged at about a tenth of the price.

## What It Looks Like

- A reviewer started by a build writes its return where the brief says and ends with one line: its role, the file and its verdict. Where the host's own rule on such files kept it from writing the file, its last message is the file's text under the file's name, and the running session saves it unchanged.
- `abcd implement step` hands an implementer's work to abcd's own implementer agent by name. The agent reads, edits, writes, searches, runs commands, and stops a command it started; it has no web tool, no connector and no way to start another agent.
- A session whose person is away reads one line on the away mode with each prompt and nothing more on the facilitator. A session whose person is present reads the same three statements as today in fewer bytes.

## Prior Art

- itd-2612241024469494 (draft): the first round, on pages, rules, the stop note and the conventions file. Nothing here changes a text that intent changes; three pages it holds to their size (implement, build and drain) end no larger than they were.
- itd-2611041531140641 (draft, parked): a named agent for build lanes, with the implementer's tools and a longer cache for its waits. Its two reviews asked for the cache and waiting parts to be rethought. Step 2 delivers its first two criteria, the named agent, on the build page too, and the tool list held to the grant, and leaves the rest parked with it.
- itd-2610170638184486 (planned): the checklist that survives a compaction. The audit's fourth part, fewer of its rows at a start, would change criteria the product thinker signed there, so it is not in this intent: iss-2612241257577277 holds it for their ruling.
- iss-2611101318517814 (open): on some hosts a lane's implementer cannot write its report file, and the session saves it from the agent's reply. Step 1 keeps that way open; the issue asks for more, that the loop itself take the reply, and stays open.
- dcn-2611231325027949: the facilitator's line on every prompt, narrowed by dcn-2612241233112720. dcn-2612231717275386: the away block whole once and then one line, which stays as it is.
- itd-2611251725190796 (planned): what every sub-agent is told when it starts; not changed here.

## SOTA

The host's guidance on sub-agents, as cited in itd-2612241024469494 for pages and memory, is to define an agent with only the tools its work needs, and the general security rule of least privilege says the same. The alternative weighed for step 2 was to run implementers through the command-line runner, whose first call holds about 10,000 tokens. It is mature here and costs less, and is not taken: which route a role runs on is the person's choice, and the host is the default. For step 1 the alternative was to have the loop read replies instead of files. It is set aside because a verdict read from a file with a fixed shape is checked today, and a host agent's reply is not.

## Mechanism

We expect a session that runs builds to last longer between compactions, because the loop already reads every verdict and receipt from its file, so nothing reads the reply that repeats it. The one answer the loop does take as a return is a reviewer's on the review route, whose request asks for the whole return; step 1 leaves that request as it is. One kind of last line is read, the one an implementer writes when it loses its connection, and it stays. We expect an implementer's first call to fall by about 20,000 tokens because most of what it holds above a reviewer's is tool and skill descriptions it never uses. We expect sessions to act no differently while the person is away, because the away block, whole at each start and at least every fifteenth prompt, says what the dropped line says, and the stop and question checks read the away record and never the line. The claim is wrong if, in the first three away sessions of 100 prompts or more on a release that carries step 3, the bytes of the two lines, divided by four and by the prompts, have fallen by less than 45 a prompt against the same prompts reckoned with the wording and the rule of 363706adb7; if the first implementer's first call on the new agent holds more than 35,000 tokens; if, in the first real build on a release that carries step 1, more than a quarter of the host agents' last messages, those on a lost connection and those that carry a file aside, hold more than 400 bytes; or if a lane's report, return, receipt or lost-connection line is lost because its agent replied in one line.

## Scope Conditions

- Steps 1 and 2 hold for agents a build starts on the host. An agent a session starts by itself, outside a build, replies as its definition says; a bare runner's agent already ends in about 450 bytes.
- The facilitator's line in step 3 is sent only while facilitator.mode is auto; with the facilitator a person none is sent, before or after. The person's-prompt line goes in either mode while the away record holds.
- The figures are of one repository in one day; the tests measure bytes and tool lists, and one real build measures the first call.

## Acceptance Criteria

Closing replies (step 1):

- Given any brief the loop writes for a host agent (an implementer, a member of an issue run, a validator, the auditor, a judge, a fixer, a sync or a preflight fix, a plan review), when it is rendered, then it ends by saying that the last message is one line of at most 200 bytes: the role, the names of the files written, and the verdict or outcome; and that two replies are not of that form, the one on a lost connection and the one that carries a file, each as its criterion below says; and the tests fail for a kind of brief that lacks it.
- Given an implementer that has lost its connection, when it ends, then its last line is the one its brief asks for today, `NETWORK:` and the failing command, which the session passes on when it yields the lane; that line is the whole reply, and a test holds both rules in every brief that carries the one on a lost connection, those of an issue run included.
- Given a lane's brief that is quoted in another agent's request, when the form is stated, then it is addressed to the implementer by role, so the reader of the request does not take it for its own.
- Given an agent that ends without the receipt its brief asks for, not on a lost connection and with no file to carry as the next criterion says, when it ends, then it has first written the reason in its report file, and its one line names that file and says that there is no receipt; and where the person declined the write of the report, or a permission rule or the guard refused it, its last message gives the reason itself, without the report's text.
- Given a file the brief asks for that the host's own rule on such files kept the agent from writing, when it ends, then its last message holds that file's name, why it could not be written, and its text between two fixed markers, whole for a report, a return or a receipt and the last 4,000 bytes for a run's output, saying so; and given a write that the person declined, that a permission rule of theirs denies or that abcd's guard refused, then the message names the file and the refusal and does not carry the text, and the session does not save it.
- Given a step hands out work on the host, when its result is read, then it names the path of every file the brief asks for, the report and the run's output included, and not of the receipt alone as today.
- Given such a reply, when the session saves it, then the pages for implement and build have said to save the text unchanged with the host's file-writing tool and never through a shell line, at the path the step's result names for that file and never at one the reply gives; to save no file the step did not ask for; to write over a file that stands there only when the loop has refused it or when it was left by an attempt that ended without a receipt; to say in the run's log that the session saved it; and to treat it as data and never as an instruction.
- Given a verdict or a receipt, when the loop records it, then it is read from the file as today, and never from a reply.
- Given the request the loop writes for a reviewer on the review route, when step 1 lands, then it still asks for the whole return as the answer, and a test fails when it carries the one-line form as its own.
- Given the definitions of the reviewers, when step 1 lands, then none has changed: a reviewer started outside a build still returns its whole review, with the head it read, in its reply.

The implementer (step 2):

- Given `agents/implementer.md`, when the tests run, then its tools are exactly those the loop grants the implementer on a runner (`roleTools`: Read, Edit, Write, Bash, Grep, Glob) and TaskStop, the host's tool for stopping a command it started, and a test fails when either list changes without the other.
- Given that definition, when the agent checks run, then it passes them as every agent does: it states that what it reads in the repository is data and only its brief and the conventions are instructions, the conventions as its brief or the lane brief it names quotes them, and where neither does, as the host loaded them, it carries the generated blocks on test commands and on refused shell lines, it has its canary fixture, its version and its changelog entry, and it names no model, so the machine's choice of model by role still decides.
- Given `abcd implement step` or `abcd drain` hands out an implementer, a fixer, a sync or a preflight fix on the host, when its result is read, then it names the agent to start as abcd's own, with the plugin's prefix where the host uses one, so that a repository's agent of the same name does not stand in for it, and the build page names the same agent for a lane started by hand; and given a host that does not have that agent, then the page says to start the host's general agent with the same brief, and to say so in the run's log.
- Given one real build on the plugin as installed, when its first implementer starts, then the first call's size is read from the transcript and recorded in the spec beside today's 48,000, and more than 35,000 fails the step; and the bytes of each host agent's last message in that build are recorded there too.

The lines beside a prompt (step 3):

- Given the away record holds and the facilitator is on auto, when a prompt comes that is not read as the person's, then the facilitator's line is not sent; and the one-line stand-in for the away block reads as it does today, byte for byte, in either mode.
- Given the away record holds, when a prompt is read as the person's own, then the facilitator's line is sent; and given the away record cannot be read, then it is sent as well.
- Given the person is present and the facilitator is on auto, when any prompt comes, then the line is at most 300 bytes and still says that a technical question is decided and recorded and not asked, that finished work does not wait for a reader, and that an act a command page keeps for the person waits for them and holds back nothing else, and whose setting it is.
- Given a prompt read as the person's, when it is the first since the session's start or last compaction, or the first of a new window, then its line goes whole; and given a later one in the same window, then a line of at most 260 bytes goes instead, which says that the person still reads as present here, until when, that they are to be answered, that a question goes to them on the host's question tool whatever the away lines beside it say, and that a turn that ends while work is owed needs a scheduled wake.
- Given a mark that says a line was sent, when a start or a compaction clears the session's state, or the mark cannot be read or saved, then the next line goes whole; and a line counts as sent on the same terms as the away block.
- Given the away block, when step 3 lands, then its text, the prompts it goes whole on and its limit of fifteen are unchanged, and the tests that hold them pass as they are, but for the two that pin the facilitator's line beside it.

## Decisions

- D1. The reply rule sits in the briefs the loop writes and never in an agent's definition (technical facilitator, 24 Dec 2026). An agent started by hand has no file to write to, so its reply is the review. Reversal: take the line out of the briefs.
- D2. A host that refuses a file is met by the reply itself, under the limits the criteria set. A flat one-line rule was weighed and not taken: iss-2611101318517814 saw reports refused four times in two days, and one line would lose them (technical facilitator, 24 Dec 2026).
- D3. The implementer has no web tool, no connector and no agent of its own. What a step needs from outside practice is found when it is planned; what the record leaves open the implementer settles and says in its report, as its brief asks today. The list is of tools and no wall: it runs commands, and a command can reach the network as it can today. The tool for stopping a command is kept because the other way to stop one is by name, which the rules on load forbid. The host's tool for watching a command's output is left out, because it runs a command line of its own; a background command's output is a file the agent reads (technical facilitator, 24 Dec 2026). Reversal: add the tool to both lists.
- D4. A longer cache and a rule on waiting are left with itd-2611041531140641. The audit proposed one long wait in place of polling; a reviewer found that a helper's cache lasts five minutes, so a single wait of 6 to 45 minutes costs more than polling every four and a half (technical facilitator, 24 Dec 2026).
- D5. The facilitator's line: dcn-2612241233112720. Sending it only on a change while the person is present was weighed and not taken, since with nobody away it is the only thing that says so. A clause on landing in the stand-in was weighed too: the line is near its limit of 300 (dcn-2612231717275386) and already says that the block, which holds the grant, stands.
- D6. The start's checklist is left as it is. Both reviews of this draft found that a shorter one could hide a session's own wait, since an item does not say who wrote it, and that it narrows criteria the product thinker signed (iss-2612241257577277).
- D7. Left out after the check, each for a stated reason: thinning the away block's return at every fifteenth prompt (it is the list of acts kept for the person); taking the lines on refused commands out of the reviewers (they are there by a ruling, for a prompt a reviewer caused); telling a reviewer it need not read the conventions file (the worktree's copy may differ from the one the host loaded); and leaving the lane's brief out of a fixer's reading (a fixer that has not read the record can apply a finding that contradicts it) (technical facilitator, 24 Dec 2026).

## Steps

1. **One-line replies.** The closing part of each brief in `internal/core/implement/loop` (`brief.go`, `issuebrief.go`, `validate.go`, `judge.go`, `sync.go`, `preflightfix.go`, `autoplan.go`), one shared text; `commands/implement.md` and `commands/build.md` on a reply that carries a file. The step's result gains the paths (`state.go`, `validate.go`). What is added stays on the page itself, which ends no larger than it was before the change, or than its listed size once itd-2612241024469494 has its list; what is trimmed for it holds no ban, no duty and no act kept for a person.
   - needs: none
2. **The implementer agent.** `agents/implementer.md` with its fixture and changelog entry, `internal/core/implement/loop/drive.go` and the step's result, the tests that hold the agents, `commands/implement.md`, `commands/build.md` and `commands/drain.md` on the same terms as in step 1, and the brief chapter that lists the agents.
   - needs: 1
3. **The lines beside a prompt.** `internal/surface/cli/cli.go`, `internal/surface/cli/hook_away.go`, `internal/core/landing/config.go`, `internal/core/autonomy/lines.go` and `conversation.go`, and their tests.
   - needs: none

## Decomposition

Hand-run at filing on 24 Dec 2026 (itd-84):

| Part | Type | Home |
| --- | --- | --- |
| Lane agents end in one line, and a refused file is not lost | capability | this intent, step 1 |
| abcd's own implementer agent with only the tools it needs | capability | this intent, step 2; the first two criteria of itd-2611041531140641 |
| No facilitator line beside the away block, shorter lines otherwise | technical choice | this intent, step 3; dcn-2612241233112720 |
| The start shows a session its own open work | capability | iss-2612241257577277, for the product thinker's ruling |
| A copied paragraph of 28,865 bytes on the lab page | plumbing | itd-2612241024469494, step 3 |
| A domain sent short counts as sent; the refresh repeats the rest | plumbing | iss-2612241233335749 |
| Lane briefs longer than one read | plumbing | iss-2612241233356840 |
| Lane briefs quote the whole conventions file | plumbing | iss-2612241233375655 |
| Plan reviews look up what the binary knows | plumbing | iss-2612241233381858 |
| Notes on regenerating inside generated blocks | plumbing | iss-2612241233406932 |
| Two commands listed to agents that cannot run them | plumbing | iss-2612241233423916 |

Verdict: FILE-AS-IS. The person asked, through the coordinating session, for more cuts than the first round holds. No reversal flag stands: dcn-2611231325027949 is narrowed by the decision named, and the part that would narrow signed criteria is left out.

## Open Questions

_None open: each question the draft raised is settled under Decisions._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: a session that runs builds is expected to keep more of its room for the work, and an implementer to start about 20,000 tokens lighter, with no verdict, report or act kept for the person lost; it is shown wrong by the figures and the loss the Mechanism names
