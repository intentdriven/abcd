---
id: itd-2612241024469494
slug: abcd-tells-an-agent-what-it-needs-once
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-3, itd-2610301346085246]
related_intents: [itd-2612181357425636]
related_issues: [iss-2612091915563299, iss-2612241039112255]
refines: [itd-2610030810350727]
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

The largest part, the away block repeated with every prompt, was cut on 23 Dec 2026 (iss-2612230853209315, dcn-2612231717275386), which by the same count leaves about 2,700. Five parts are left, measured on the default branch at 363706adb7:

- **Command pages.** 25 of the 45 pages are over 20,000 bytes. The host puts an invoked page back after every compaction. Its documentation says it keeps the first 5,000 tokens of a page; the measured sessions got back about 60,000 bytes. By either figure a long page comes back without its end, so it costs the most and still fails to deliver what it says last. Five pages came back in the three sessions: capture (71,709 bytes), intent (118,272), lab (71,547), update (30,339) and ideate (21,046).
- **The stop hook's note.** Each time the hook keeps a session going it sends about 2,000 bytes. Between 72 and 74 per cent of that is notes on what it could not read or why something is not owed, and between 88 and 97 per cent of the notes' wording had already been sent to the same session since its last compaction.
- **The first rules.** When many rule domains match a prompt, each is sent as its first rule and the command that prints the rest. Those first rules fill the bundled domains' 7,000 bytes almost to the end (iss-2612091915563299), and the longest in this repository is 1,359 bytes.
- **The conventions file.** AGENTS.md is 32,757 bytes and goes into every session at its start and after every compaction. Beside each rule it carries the reason, the history and the record ids, which only a reader who questions the rule needs.
- **The managed block.** abcd writes the same 7,845 bytes into the conventions file of each managed repository that asked for it (setup's default writes none), abcd's own among them. Most of them tell a person how to set rules up. They end by naming a page of abcd's own design record, which no other repository has, so outside this repository that pointer leads nowhere (iss-2612241039112255).

By the count's own model of a 200-prompt session, the five together save about 205,000 tokens, near 1,030 a prompt: about 100,000 from the pages, 56,000 from the stop note, 24,000 from the conventions file, 16,000 from the managed block and under 10,000 from the rules. The model is an estimate, and each step's test measures bytes instead.

## What It Looks Like

- An agent that runs one of the five pages reads at most 20,000 bytes: when to use the command, the calls, every act kept for a person and every ban. Where a part of the work needs more, the page names a topic and the point before which to read it, and `abcd explain <command> --topic <name>` prints it from the binary that is running.
- An agent kept going by the stop hook reads what is owed, what comes next and what it may not touch, as today. A note it has already been given is not repeated: one line says how many notes given earlier still stand.
- A first rule states its duty or ban, and the line after it names the command that prints the rest where there is more.
- AGENTS.md states every rule it states today, in fewer words, and names the record or page that holds the reason.
- The conventions file of a managed repository says in under 2,000 bytes how rules arrive, how to print them and how to force one on. A person who wants to change rules, or an agent asked to, reads the rest with `abcd explain rules --topic <name>`, in any repository.

## Prior Art

- itd-3 (shipped): the rules loader, which sends a rule when a prompt needs it; this intent shortens what it sends first.
- itd-2610301346085246 (shipped): `abcd explain`, the running binary's own answer to how a command is called; this intent adds topics to it.
- dcn-2612231717275386: the away block whole once, then one line. Step 2 does the same for the stop hook's notes, with the same safeguards.
- dcn-2612230244353987: `abcd explain <verb>` answers an agent in at most 40 lines, because a host shows only the first 2 KB of a very long answer. A topic is a separate answer with its own limit, and the list of topics fits inside the 40 lines.
- iss-2610031012543135 (resolved): the first trim of AGENTS.md, which moved detail under the rules loader and set the pattern of its test.
- iss-2612061204507967 (open): a size limit can hold on each branch and fail on their merge. This intent adds limits, so that issue's check matters more; it is not a condition of this one.
- itd-2609292107351737 (draft) and iss-2611041527357428 (open) measure what sessions cost and whether long ones should rotate; neither shortens a text.
- iss-2612170206216925 (open): the stop hook also keeps a session going that can only wait, and each such stop costs a whole turn. Step 2 shortens what the hook says and does not change when it stops; that issue does.
- dcn-2612181357376227: the product thinker ruled on 18 Dec 2026 that command pages are split by sub-verb under a byte budget and carry procedure only, with behaviour left to the binary and reasons to the record (prn-a-page-carries-procedure). itd-2612181357425636 (draft) carries that ruling for all 45 pages together with each role's own verbs, and iss-2612181406377027 (open) names the pages. Step 3 is its first part, for the five pages the measured sessions paid for most, in the shape the principle sets; the other pages, the roles and the one verb list stay with that draft (D11).
- iss-2612181426599758 (open): nothing ties what `abcd explain` says to what the binary does. A topic is written by hand like a page and can drift the same way; the checks in step 3 hold its commands and flags, and that issue holds the rest.
- iss-2610010618373016 and iss-2610020700529281 (both open): two earlier reports on the same block from repositories that carry it. Step 1 takes from them the short text, no path and no record id that only abcd's own repository has, and plain characters. It leaves where the block stands in the file and the pointers in the memory folder's README; those stay with the two records, which step 1 therefore does not resolve and which are not linked as this intent's own, so that a drain may still take them. That the block was written into two conventions files is settled: abcd writes AGENTS.md alone (itd-2610030814013772). iss-2612241039112255 repeats a part of the first.
- Found nothing on the size of the stop note: searched the intents, issues and decisions.

## SOTA

The host's guidance, read on 24 Dec 2026, is the outside practice this rests on: its skills page asks for a page under 500 lines with detail in supporting files read when needed, and says a page is cut to its first 5,000 tokens after a compaction (code.claude.com/docs/en/skills); its memory page asks for a short conventions file, since a longer one costs context and is followed less well (code.claude.com/docs/en/memory). The alternative weighed was plain reference files beside the pages, as that guidance describes. It is mature and is set aside for one reason: a page ships with the plugin and may be older or newer than the binary that runs, while a topic is always of the same version as the binary that prints it. The path is a native floor: the same topic files could be shipped beside the pages later.

## Mechanism

We expect the tokens abcd adds for each prompt to fall to about 1,700 because the same texts are now sent again and again to a session that already has them, and because a page under the host's limit comes back once and whole. We expect agents to follow the rules at least as well because no ban and no act kept for a person leaves the text that is always sent; reasons, rare detail, what the binary refuses by itself and the duties of a single step do, and the page names the topic before that step. Two texts move whole: the generated asking rules, to the topic each interview reads first, and the managed block's account of the bundled domains, of which the block keeps the two rules that must hold before any domain is sent. The claim is wrong if, in the first three sessions of 100 prompts or more on a release that carries all five steps, the bytes of abcd's hook texts, put-back pages, printed topics and conventions file in each session's transcript, divided by four and by the number of times the prompt hook ran, which is how the figures above were counted, still come to more than 2,200 a prompt, which is less than half the saving expected; or if a session is found to have acted past a rule whose wording one of the steps changed.

## Scope Conditions

- Sessions on a host that puts invoked command pages and the conventions file back after a compaction, as Claude Code does.
- Long autonomous sessions of 100 prompts or more; a short session saves only on what it loads once.
- The host's limits as documented on 24 Dec 2026: 10,000 characters for one hook's output and 5,000 tokens for a page put back after a compaction.

## Acceptance Criteria

The managed block (step 1):

- Given the block abcd writes into a conventions file, when the tests run, then a block over 2,000 bytes fails them, its fences and its notice against hand edits included.
- Given a session that has read only the block, then it has read that a hook sends the rules a prompt matches, that `abcd rules` prints them all and `abcd rules <DOMAIN>` one, that a prompt opening with `*<DOMAIN>` forces one on, the names of the domains abcd ships, and that a sub-agent, and any agent where no hook runs, runs `abcd rules --prompt` with its task at its start, which names the domains the task matches in a few hundred bytes, then prints each of those with `abcd rules <DOMAIN>` and follows it; the block never asks for all of them, which are 115,391 bytes here and more than a host shows of one answer.
- Given the block, when it is shortened, then it still holds, in every repository that has it, the rule on files (a file an agent reads back goes in a directory it makes itself under abcd's home, never under a shared conventional name, never in the host's shared scratchpad, not even for one turn, and is removed by its exact path; a lane's own file stays in that lane's worktree tier; dcn-2612231137007899) and the rule on processes (never kill by name or pattern; background load on a person's machine only with their explicit consent and with a cap below the number of its cores), and the tests that hold the first today keep holding it there.
- Given the topic on a checkout another account owns, when it is read, then it says first that admitting such a checkout is the person's act; and given the block names a topic to read before an act, when the binary in use cannot print it, then the block has already said to stop before that act and update abcd.
- Given each fact the block held at 363706adb7, when it is shortened, then a committed table names where the fact is now (the block, a topic of `abcd explain rules`, or the domain whose rule it repeated) with a distinctive phrase, checked by both reviewers, and the tests fail when the phrase is not there.
- Given a repository that holds no design record of abcd's, when an agent follows any pointer in the block, then it names a command of the binary and never a file the repository may not have; and the block holds no id of a record of abcd's and no character outside ASCII, and a test fails when it does.
- Given a managed repository whose conventions file holds the earlier block, when setup next runs there, then the block is replaced as any changed block is today, and not a byte outside the fences changes.
- Given abcd's own AGENTS.md, when the block is shortened, then it still holds the block abcd writes, byte for byte, and the two rules above are read there once, in the block.
- Given a command with topics, when `abcd explain <command> --topic <name>` runs, then the topic is printed and the exit is 0; and given a name the command does not have, then the exit is 2 and the names it has are listed; and given `abcd explain <command>`, then its topics are listed within the first 40 lines of the answer.

The stop note (step 2):

- Given a stop that keeps the session going, when the hook sends its text, then the owed count, the next item with every word on what may not be done to it, the list of what else is owed with its own warning on branches, the route for a push, the line on declined calls and the sentence on dropped branches (iss-2612162309243963) are whole every time, and only the check's notes are ever counted instead of sent.
- Given a note the session has been given since its last compaction or start, when the next stop makes the same note, then, unless a criterion below sends it whole, it is counted in one line that says how many notes given earlier still stand; and given a note not made at the stop before, or never given, then it goes whole.
- Given a note saying that an owed item may be another session's or may be held by a release because something could not be read, when any stop makes it, then it goes whole every time; and so does the note that a branch may be another live session's and is to be left unless this session made it, since nothing but that note says so.
- Given a note that a live session or a drive holds other work, that a pull request waits on a release cut (`abcd land` holds it back by itself), that the working copy is shared, or that a branch could not be told landed and so is not owed, when the session has been given it since its last compaction or start, then it is counted instead of sent.
- Given two notes of one kind about the same branches, pull requests or sessions whose times or ages differ, when they are compared, on the whole subject before any cleaning or cutting, then they are the same note; and given any change in what a note covers, an item it only counts included, then it is a new one.
- Given the record of notes given keeps its own count of stops, when that count reaches a multiple of fifteen, then every note goes whole, as the away block does on its prompts; and given a mark dated ahead of the count, then it counts as not given.
- Given the record of notes given, when it is written, then it is a file of its own in the store under the person's home that holds the away block's mark, never in the working copy, and no part of the state the stop is judged by.
- Given that record is missing, unreadable, over its size, written by another version, not a regular file, or writable by another account, when the hook sends its text, then every note goes whole and the stop is judged exactly as it would have been.
- Given a note went out only in the person's line, or in a text the hook could not finish writing, or in one longer than the host's limit, when the next stop comes, then it does not count as given.
- Given the stop hook's reason becomes the line a person reads, when it is drawn, then no note in it is replaced by the count, and the line is cut where it is cut today.
- Given the code that makes a note, when the tests run, then a table lists every kind with whether it goes whole every time, and a kind missing from the table goes whole every time and fails the test; a kind no criterion above names is classed by D5's question, whether what it warns of may be in the owed set.

The command pages (step 3):

- Given the pages for capture, intent, update, ideate and lab, when the tests run, then a page over 20,000 bytes, its generated blocks included, fails them; and given any other page over that, then it fails them when it is longer, without its generated blocks, than the size a committed list gives it.
- Given each of the five pages before the change, when it is shortened, then a committed table holds one distinctive phrase for each ban (a sentence telling the agent not to do something), each act kept for a person, each duty and each refusal that writes nothing, and one more for each exception a rule has, taken from the page as it was and checked by both reviewers; the table names the commit it was taken at and how many sentences there carry a word from a fixed list (never, only, must not, refuse and their like), each with a row or a stated reason for none; and the tests fail when a ban or a person's act is not on the page, or a duty or a refusal is on neither the page nor its topics. The page is read whole for the table; the word list is a check on it and not its source. The generated asking block moves whole to its topic and needs no row. A match in a code block, a generated block or a pointer to a topic does not count, and the review of the change, not the test, is what catches a rule taken out on purpose.
- Given one of the five pages, when its first 8,000 bytes are read, then every act kept for a person and every ban is already stated.
- Given one of the five pages, when it is read to its end, then it ends with its pointers, the `abcd explain` calls for what the binary does and the record ids for why, and each resolves (prn-a-page-carries-procedure).
- Given a part of a page that serves one sub-verb, when it moves, then it goes to a topic of that sub-verb, or to several where one would pass the limit (the planning interview's part is 32,832 bytes today), so an agent reads the page and the topics of the sub-verb it runs and no other's.
- Given a reason or a behaviour that only the page holds, when it is cut, then it has first been put where it belongs, the topic for behaviour and a decision or an ADR for a reason that still binds, and the committed table names that place for each.
- Given a duty that belongs to one step of the work, when it moves to a topic, then the page names that topic before that step.
- Given any topic, when the tests run, then one over 20,000 bytes fails them, and so does a topic that neither a page nor the managed block names, or a name for a topic that does not exist.
- Given a page naming a topic to read before an act, when the binary in use cannot print it, then the page has already said to stop before that act and update abcd.
- Given a topic that names a command or a flag the binary does not have, when the page checks run, then they fail on it as they do on a page.
- Given the asking rules' limits written in their one place, when a limit changes, then the topic that carries the generated block changes with it and the page's test fails until it is regenerated (dcn-2612241039083648).

The rules (step 4):

- Given every bundled domain rendered in the short form the hook sends (the header, each heading, each first rule and each line naming the command for the rest), when the bytes are added up, then they come to at most 6,500, against 6,874 at 363706adb7, which leaves 500 of the 7,000 for a new domain's; and when they do not, the test names the longest and says to shorten a first rule or move part of it to the domain's next rule, never to raise the limit.
- Given the DOGFOODING, CONCURRENCY and QUOTING domains of this repository, when the tests run, then a first rule over 800 bytes fails them.
- Given a domain whose first rule is shortened, when the tests run, then a table holds a distinctive phrase for each duty, ban and exception the first rule had, checked by both reviewers, and they fail when the new first rule lacks one.
- Given one prompt for each domain, when it is composed with the same room as before the change, then no domain sends more bytes than a committed table of the sizes before says; and given a later change that adds a rule on purpose, then that change takes the table's sizes again and says so.

The conventions file (step 5):

- Given AGENTS.md, when the tests run, then more than 16,500 bytes outside the block abcd manages fails them, against 24,873 at 363706adb7.
- Given AGENTS.md before the change, when it is shortened, then a committed table holds a distinctive phrase for each of its rules, outside the block abcd manages, checked by both reviewers, and the tests fail when the file lacks one; the rules on using `scripts/abcd.sh`, on what only a person starts or signs off, on new dependencies, on where a worktree goes, on reserving, on a peer's work, on a verifier's copy, on a release in progress, on the local tier, on the three trailer forms and the human author, and on re-reading outward text are each among them.
- Given the block abcd writes into AGENTS.md, when step 5 changes the file, then it changes neither the block nor the file under `internal/core/ahoy/defaults` the block is written from.

## Decisions

- D1. The away block is out of scope. dcn-2612231717275386 governs it. A throwaway test on the default branch's code found the block goes whole twice at a session's start and after each compaction, from the start hook and again with the next prompt, about 4,800 bytes more each time; that is kept, because the second copy makes good a start whose text was lost, and it is worth about 13,000 tokens in 200 prompts (technical facilitator, 24 Dec 2026). Reversal: have the start hook's send count as given.
- D2. First rules are shortened and the budget stays (dcn-2612241039073989). A long domain's later rules are left alone: they are not sent beside other domains today, and a shorter domain could start to be sent whole, which adds text.
- D3. Detail that leaves a page becomes a topic file built into the binary and printed by `abcd explain <command> --topic <name>`; the files live under `internal/`, never under `commands/`, which the host would offer as commands of their own (technical facilitator, 24 Dec 2026). Reversal: ship the same files beside the pages.
- D4. The limit for a page is 20,000 bytes, the four-bytes-a-token reading of the 5,000 tokens the host documents it keeps. The five pages are the ones the measured sessions had put back; ideate and update need trimming more than splitting. The other pages may not grow, and shortening them is iss-2612241039093785. A sort of every rule on the three longest pages, done on 24 Dec 2026, puts them at about 18,200 (capture), 16,900 (intent) and 16,800 bytes (lab) when a single step's duties and the binary's own refusals go to topics, and over the limit when every duty stays, so the duties of a single step move (technical facilitator, 24 Dec 2026). Reversal: change the constant beside its grounds.
- D5. Every kind of note goes whole at least once. A note that a failed read may have let a peer's item or a held release into the owed set goes whole every time, because the item it warns of is the one the agent is told to work on. A note that a peer holds other work goes whole once and is then counted: that work is not in the owed set, and this is the note that repeats most. Only counting notes on a failed read was weighed and set aside, since those carry the first kind of warning. A command that asks for the counted notes again was weighed too and left out: each comes back whole after a compaction and at least every fifteenth stop (technical facilitator, 24 Dec 2026). What stays open, as it does for the stop check's other state: a process of the person's own account can write the record and so have a note counted that was never given. The next item's own words, and every note on an owed item, go whole all the same. Reversal: send every note whole at every stop.
- D6. The asking rules move into a topic of their own, which the planning interview's topic and the pages of the other interviews name, so no interview reads another's steps (dcn-2612241039083648).
- D7. AGENTS.md is held to 16,500 bytes outside the managed block, so that each limit judges its own text; with the block of step 1 the file comes to about 18,500, against 32,757. No rule moves out of the file, because on a host with no hooks no rule is sent (technical facilitator, 24 Dec 2026). Reversal: raise the test's limit, the whole file never past the 32,768 bytes its smallest reader takes.
- D8. When the DOGFOODING rules are recalled is left as it is. Narrowing its list was weighed: 75 to 86 per cent of the texts the hook read as prompts in the measured sessions, notices and messages from other sessions among them, name abcd or a path that holds it, so it would save almost nothing and would reopen iss-2609251357387577 (technical facilitator, 24 Dec 2026).
- D9. The block is shortened wherever abcd writes it (dcn-2612241126373498, the product thinker's ruling). Its detail goes to topics of `abcd explain rules`. The page of the design record that the block names today was the first place considered, and it cannot serve: only abcd's own repository has it. A page of the published documentation was weighed too and left out, since an agent may have no network and the page may describe another version than the binary (technical facilitator, 24 Dec 2026). Reversal: publish the same topic files as a page and name both.
- D10. The managed block goes first. The product thinker made it a priority, and it brings in the topics with one small user before five pages rest on them (technical facilitator, 24 Dec 2026).
- D11. Step 3 carries out the ruling of dcn-2612181357376227 for five pages and does not wait for itd-2612181357425636, which also changes who sees which verb and needs its own interview. A sub-verb's part is a topic the binary prints and not a page file of its own, for the reason in D3; that draft may still choose page files, and the topics' text would move as it is (technical facilitator, 24 Dec 2026). Reversal: hold step 3 until that draft is planned.
- D12. On the lab page one paragraph of 28,865 bytes repeats how the guard reads a command line, which the guard's own page holds. It is cut to a pointer, and what else the paragraph holds stays: the states of a hand-off, that a runner's copy is never made by hand, the rules on hidden tests, and the two acts kept for the person (technical facilitator, 24 Dec 2026).

## Steps

1. **The managed block, and topics.** Topics in `internal/core/surface` and `internal/surface/cli/explain.go`, `commands/explain.md` and the check that a named topic exists; the block in `internal/core/ahoy/defaults/claude-md-marker-block.md` and in `AGENTS.md`, the topic files for `rules`, and the tests that hold the block's wording (`internal/core/ahoy/marker_domains_test.go`, `internal/core/ahoy/noindex_block_test.go`, `internal/core/lint/conventionsfile_test.go`), which hold the same facts in their new home, the way to silence GRILL among them (planned in spc-2610030944505997 as a line of the block, now in the topic on overrides). Resolves iss-2612241039112255.
   - needs: none
2. **The stop note.** `internal/core/autonomy` (a kind and a subject for each note, `owedReason`), `internal/core/rules` (the store that holds the away block's mark, for the record of notes given) and `internal/surface/cli` (`hook_stop.go`, the reset the start and compaction hooks run, the stop chapter of the brief). The test measures the bytes of two stops that make the same notes.
   - needs: none
3. **Shorter command pages.** The pages' topic files, the page checks in `internal/core/lint`, `cmd/asking-sync`, the interview pages that point at the asking rules (`commands/reflect.md`, `commands/embark.md`, `commands/ahoy.md`) and the two agents that do (`agents/reflection-composer.md`, `agents/planning-interviewer.md`), with the tests that name the block's marker (`cmd/asking-sync`, `cmd/command-facts-sync`, `internal/surface/cli/rules_grill_domain_test.go`) and the two brief chapters that send a reader to it (`05-internals/03-configuration.md`, `05-internals/04-universal-patterns.md`), the size test and its list, then the five pages, one commit each, with the tests that hold their wording (20 test files name one of them).
   - needs: 1
4. **Shorter first rules.** `internal/core/rules` (LEAVING, LOAD, SCRATCH), `.abcd/rules.json` (DOGFOODING, CONCURRENCY, QUOTING) and their tests. Resolves iss-2612091915563299.
   - needs: none
5. **Shorter conventions file.** `AGENTS.md` outside the managed block, and the tests that read it (`internal/core/lint/conventionsfile_test.go`, `internal/core/lint/precheck_test.go`, `internal/surface/cli/ahoy_worktree_test.go`).
   - needs: none

## Decomposition

Hand-run at filing on 24 Dec 2026, again after the two draft reviews, and again when the fifth cut was ruled in (itd-84):

| Part | Type | Home |
| --- | --- | --- |
| Command pages an agent gets back whole, with detail on demand | capability | this intent, step 3 |
| A stop note that does not repeat itself | capability | this intent, step 2 |
| Shorter first rules, budget kept | plumbing | this intent, step 4; dcn-2612241039073989 |
| Shorter conventions file | plumbing | this intent, step 5 |
| The asking rules leave the page for a topic | technical choice | dcn-2612241039083648 |
| Shortening the block abcd writes into a conventions file | capability | this intent, step 1; ruled in dcn-2612241126373498 |
| The other twenty long pages | plumbing | iss-2612241039093785, under itd-2612181357425636 |
| The away block once, then one line | capability | already shipped, iss-2612230853209315 |
| Measuring what a session costs | capability | already draft itd-2609292107351737 |

Verdict: FILE-AS-IS. The person asked, through the coordinating session, for the measured cuts to be planned and built. Typed links: builds on itd-3 and itd-2610301346085246; refines itd-2610030810350727, whose criterion A7 is met by the intent page's topic instead of the page itself; step 1 resolves iss-2612241039112255 and step 4 resolves iss-2612091915563299. No reversal flag stands.

## Open Questions

_None open: each question the draft raised is settled under Decisions._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the tokens abcd adds for each prompt are expected to fall from about 2,700 to about 1,700 in long sessions with every rule kept; it is shown wrong if the first three sessions of 100 prompts or more on a release carrying all five steps still take more than 2,200 a prompt, or if a session acts past a rule whose wording a step changed
