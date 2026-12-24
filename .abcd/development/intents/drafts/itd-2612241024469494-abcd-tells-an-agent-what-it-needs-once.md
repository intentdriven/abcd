---
id: itd-2612241024469494
slug: abcd-tells-an-agent-what-it-needs-once
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-3, itd-2610301346085246]
related_issues: [iss-2612091915563299]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# abcd spends far fewer tokens on telling an agent how to work

## Press Release

> abcd tells an agent what it needs, once, in few words. A session under abcd reads short command pages, a short conventions file and short rules, and reads the detail behind them only when the work reaches it. A note the session has already been given is not given again until it changes. Every rule is still there, one command away, and every act kept for the person is still written out in full. "Half of what filled a long session used to be instructions I had already given it," said Maya, an autonomous-development practitioner. "Now the room goes to the work."

## Why This Matters

Everything abcd says to an agent takes room the work could use, and it is paid for more than once: a text sent into a session is read again at every later step until the host summarises the conversation, and much of it is then sent again. A read-only count on 24 Dec 2026 over three recent sessions of this repository, by size alone and at four bytes a token, found abcd adding between 3,200 and 4,600 tokens for each prompt, about 3,900 on average.

The largest part, the away block repeated with every prompt, was cut on 23 Dec 2026 (iss-2612230853209315, dcn-2612231717275386), which by the same count leaves about 2,700. Four parts are left, measured on the default branch at 363706adb7:

- **Command pages.** 25 of the 45 pages are over 20,000 bytes. The host puts an invoked page back after every compaction. Its documentation says it keeps the first 5,000 tokens of a page; the measured sessions got back about 60,000 bytes. By either figure a long page comes back without its end, so it costs the most and still fails to deliver what it says last. Five pages came back in the three sessions: capture (71,709 bytes), intent (118,272), lab (71,547), update (30,339) and ideate (21,046).
- **The stop hook's note.** Each time the hook keeps a session going it sends about 2,000 bytes. Between 72 and 74 per cent of that is notes on what it could not read or why something is not owed, and between 88 and 97 per cent of the notes' wording had already been sent to the same session since its last compaction.
- **The first rules.** When many rule domains match a prompt, each is sent as its first rule and the command that prints the rest. Those first rules fill the bundled domains' 7,000 bytes almost to the end (iss-2612091915563299), and the longest in this repository is 1,359 bytes.
- **The conventions file.** AGENTS.md is 32,757 bytes and goes into every session at its start and after every compaction. Beside each rule it carries the reason, the history and the record ids, which only a reader who questions the rule needs.

By the count's own model of a 200-prompt session, the four together save about 190,000 tokens, near 950 a prompt: about 100,000 from the pages, 56,000 from the stop note, 24,000 from the conventions file and under 10,000 from the rules. The model is an estimate, and each step's test measures bytes instead.

## What It Looks Like

- An agent that runs one of the five pages reads at most 20,000 bytes: when to use the command, the calls, every act kept for a person and every ban. Where a part of the work needs more, the page names a topic and the point before which to read it, and `abcd explain <command> --topic <name>` prints it from the binary that is running.
- An agent kept going by the stop hook reads what is owed, what comes next and what it may not touch, as today. A note it has already been given is not repeated: one line says how many notes given earlier still stand.
- A first rule states its duty or ban and names the command that prints the rest.
- AGENTS.md states every rule it states today, in fewer words, and names the record or page that holds the reason.

## Prior Art

- itd-3 (shipped): the rules loader, which sends a rule when a prompt needs it; this intent shortens what it sends first.
- itd-2610301346085246 (shipped): `abcd explain`, the running binary's own answer to how a command is called; this intent adds topics to it.
- dcn-2612231717275386: the away block whole once, then one line. Step 1 does the same for the stop hook's notes, with the same safeguards.
- dcn-2612230244353987: `abcd explain <verb>` answers an agent in at most 40 lines, because a host shows only the first 2 KB of a very long answer. A topic is a separate answer with its own limit, and the list of topics fits inside the 40 lines.
- iss-2610031012543135 (resolved): the first trim of AGENTS.md, which moved detail under the rules loader and set the pattern of its test.
- iss-2612061204507967 (open): a size limit can hold on each branch and fail on their merge. This intent adds limits, so that issue's check matters more; it is not a condition of this one.
- itd-2609292107351737 (draft) and iss-2611041527357428 (open) measure what sessions cost and whether long ones should rotate; neither shortens a text.
- Found nothing on the length of a command page or the size of the stop note: searched the intents, issues and decisions.

## SOTA

The host's guidance, read on 24 Dec 2026, is the outside practice this rests on: its skills page asks for a page under 500 lines with detail in supporting files read when needed, and says a page is cut to its first 5,000 tokens after a compaction (code.claude.com/docs/en/skills); its memory page asks for a short conventions file, since a longer one costs context and is followed less well (code.claude.com/docs/en/memory). The alternative weighed was plain reference files beside the pages, as that guidance describes. It is mature and is set aside for one reason: a page ships with the plugin and may be older or newer than the binary that runs, and detail the binary prints cannot disagree with it. The path is a native floor: the same topic files could be shipped beside the pages later.

## Mechanism

We expect the tokens abcd adds for each prompt to fall to about 1,800 because the same texts are now sent again and again to a session that already has them, and because a page under the host's limit comes back once and whole. We expect agents to follow the rules at least as well because no rule, ban or act kept for a person leaves the text that is always sent; only reasons and rare detail do. The claim is wrong if, in the first three sessions of 100 prompts or more on a release that carries all four steps, the bytes of abcd's hook texts, put-back pages and conventions file, divided by four and by the prompts, still come to more than 2,300 a prompt; or if a session is found to have acted past a rule whose wording one of the steps changed.

## Scope Conditions

- Sessions on a host that puts invoked command pages and the conventions file back after a compaction, as Claude Code does.
- Long autonomous sessions of 100 prompts or more; a short session saves only on what it loads once.
- The host's limits as documented on 24 Dec 2026: 10,000 characters for one hook's output and 5,000 tokens for a page put back after a compaction.

## Acceptance Criteria

The stop note (step 1):

- Given a stop that keeps the session going, when the hook sends its text, then the owed count, the next item with every word on what may not be done to it, the route for a push, the line on declined calls and the sentence on dropped branches (iss-2612162309243963) are whole every time, and only the check's notes are ever counted instead of sent.
- Given a note the session has been given since its last compaction or start, when the next stop makes the same note, then it is counted in one line that says how many notes given earlier still stand; and given a note not made at the stop before, or never given, then it goes whole.
- Given a note saying that an owed item may be another session's or may be held by a release because something could not be read, when any stop makes it, then it goes whole every time.
- Given two notes of one kind about the same branches, pull requests or sessions whose times or ages differ, when they are compared, then they are the same note; and given a change in what a note is about, then it is a new one.
- Given a note was given whole, when fifteen stops have passed since, then it goes whole again, as the away block does.
- Given the record of notes given is missing, unreadable, over its size, written by another version or not trusted, when the hook sends its text, then every note goes whole, and the stop is judged exactly as it would have been: the record is a file of its own and no part of the state the judgement reads.
- Given the hook could not finish writing its text, or the text was longer than the host's limit, when the next stop comes, then no note in it counts as given.
- Given the stop hook's reason becomes the line a person reads, when it is drawn, then every note is whole.
- Given the code that makes a note, when the tests run, then a table lists every kind with whether it goes whole every time, and a kind missing from the table goes whole every time and fails the test.

The command pages (step 2):

- Given the pages for capture, intent, update, ideate and lab, when the tests run, then a page over 20,000 bytes fails them; and given any other page over that, then it fails them when it is longer, without its generated blocks, than the size a committed list gives it.
- Given each of the five pages before the change, when it is shortened, then a committed table holds one distinctive phrase for each ban, each act kept for a person and each refusal that writes nothing, taken from the page as it was and checked by both reviewers; and the tests fail when a ban or a person's act is not on the page, or a refusal is on neither the page nor its topics.
- Given one of the five pages, when its first 8,000 bytes are read, then every act kept for a person is already stated.
- Given a page naming a topic, when `abcd explain <command> --topic <name>` runs, then the topic is printed and the exit is 0; and given a name the command does not have, then the exit is 2 and the names it has are listed; and given `abcd explain <command>`, then its topics are listed within the 40 lines the answer keeps to.
- Given any topic, when the tests run, then one over 20,000 bytes fails them, and so does a topic no page names or a page naming a topic that does not exist.
- Given a page naming a topic to read before an act, when the binary in use cannot print it, then the page has already said to stop before that act and update abcd.
- Given a topic that names a command or a flag the binary does not have, when the page checks run, then they fail on it as they do on a page.
- Given the asking rules' limits written in their one place, when a limit changes, then the topic that carries the generated block changes with it and the page's test fails until it is regenerated (dcn-2612241039083648).

The rules (step 3):

- Given every bundled domain, when the headings and first rules are added up, then they come to at most 6,300 bytes, and the test names the longest when they do not.
- Given a domain whose first rule is shortened, when the tests run, then a table holds a distinctive phrase for each duty and ban the first rule had, and they fail when the new first rule lacks one.
- Given one prompt for each domain, when it is composed before and after the change with the same room, then no domain sends more bytes than before.

The conventions file (step 4):

- Given AGENTS.md, when the tests run, then a file over 24,000 bytes fails them.
- Given AGENTS.md before the change, when it is shortened, then a committed table holds a distinctive phrase for each of its rules, outside the block abcd manages, and the tests fail when the file lacks one; the rules on using `scripts/abcd.sh`, on what only a person starts or signs off, on new dependencies, on where a worktree goes, on reserving, on a peer's work, on a verifier's copy, on a release in progress, on the local tier, on the three trailer forms and the human author, and on re-reading outward text are each among them.
- Given the block abcd writes into AGENTS.md, when this intent ships, then the block is unchanged.

## Decisions

- D1. The away block is out of scope. dcn-2612231717275386 governs it. A throwaway test on the default branch's code found the block goes whole twice at a session's start, from the start hook and again with the first prompt, about 4,800 bytes; that is kept, because the second copy makes good a start whose text was lost, and it is worth about 13,000 tokens in 200 prompts (technical facilitator, 24 Dec 2026). Reversal: have the start hook's send count as given.
- D2. First rules are shortened and the budget stays (dcn-2612241039073989). A long domain's later rules are left alone: they are not sent beside other domains today, and a shorter domain could start to be sent whole, which adds text.
- D3. Detail that leaves a page becomes a topic file built into the binary and printed by `abcd explain <command> --topic <name>`; the files live under `internal/`, never under `commands/`, which the host would offer as commands of their own (technical facilitator, 24 Dec 2026). Reversal: ship the same files beside the pages.
- D4. The limit is 20,000 bytes, the four-bytes-a-token reading of the 5,000 tokens the host documents it keeps. The five pages are the ones the measured sessions had put back; ideate and update need trimming more than splitting. The other pages may not grow, and shortening them is iss-2612241039093785 (technical facilitator, 24 Dec 2026). Reversal: change the constant beside its grounds.
- D5. Every kind of note goes whole at least once, and what could cost a peer's work or a release goes whole every time. The first draft only counted notes on a failed read; both plan reviews showed that these carry the warning that an owed item may be a peer's (technical facilitator, 24 Dec 2026). Reversal: send every note whole at every stop.
- D6. The asking rules move with the planning interview into a topic (dcn-2612241039083648).
- D7. AGENTS.md is held to 24,000 bytes, not less: 8,111 of them are abcd's managed block, whose text goes into every managed repository, so shortening it is the product thinker's to rule on (iss-2612241039112255). No rule moves out of the file, because a host with no hooks reads nothing else (technical facilitator, 24 Dec 2026). Reversal: raise the test's limit, never past the 32,768 bytes its smallest reader takes.
- D8. When the DOGFOODING rules are recalled is left as it is. Narrowing its list was weighed: 75 to 86 per cent of the measured prompts name abcd itself, so it would save almost nothing and would reopen iss-2609251357387577 (technical facilitator, 24 Dec 2026).

## Steps

1. **The stop note.** `internal/core/autonomy` (a kind and a subject for each note, `owedReason`, the record of notes given) and `internal/surface/cli` (`hook_stop.go`, the reset the start and compaction hooks run, the stop chapter of the brief). The test measures the bytes of two stops that make the same notes.
   - needs: none
2. **Shorter command pages.** Topics in `internal/core/surface` and `internal/surface/cli/explain.go`, the topic files, `commands/explain.md`, the page checks in `internal/core/lint`, `cmd/asking-sync`, the size test and its list, then the five pages, one commit each, with the tests that hold their wording (20 test files name one of them).
   - needs: none
3. **Shorter first rules.** `internal/core/rules` (LEAVING, LOAD, SCRATCH), `.abcd/rules.json` (DOGFOODING, CONCURRENCY, QUOTING) and their tests. Resolves iss-2612091915563299.
   - needs: none
4. **Shorter conventions file.** `AGENTS.md` outside the managed block, and `internal/core/lint/conventionsfile_test.go`.
   - needs: none

## Decomposition

Hand-run at filing on 24 Dec 2026 and again after the two draft reviews (itd-84):

| Part | Type | Home |
| --- | --- | --- |
| Command pages an agent gets back whole, with detail on demand | capability | this intent, step 2 |
| A stop note that does not repeat itself | capability | this intent, step 1 |
| Shorter first rules, budget kept | plumbing | this intent, step 3; dcn-2612241039073989 |
| Shorter conventions file | plumbing | this intent, step 4 |
| The asking rules leave the page for a topic | technical choice | dcn-2612241039083648 |
| Shortening the block in every managed repository | product question | iss-2612241039112255 |
| The other twenty long pages | plumbing | iss-2612241039093785 |
| The away block once, then one line | capability | already shipped, iss-2612230853209315 |
| Measuring what a session costs | capability | already draft itd-2609292107351737 |

Verdict: FILE-AS-IS. The person asked, through the coordinating session, for the measured cuts to be planned and built. Typed links: builds on itd-3 and itd-2610301346085246; step 3 resolves iss-2612091915563299. No reversal flag stands.

## Open Questions

_None open: each question the draft raised is settled under Decisions._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the tokens abcd adds for each prompt are expected to fall from about 2,700 to about 1,800 in long sessions with every rule kept; it is shown wrong if the first three sessions of 100 prompts or more on a release carrying all four steps still take more than 2,300 a prompt, or if a session acts past a rule whose wording a step changed
