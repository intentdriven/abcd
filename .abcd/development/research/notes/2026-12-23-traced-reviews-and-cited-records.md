# Whether a review can be traced, and whether cited records help a reviewer

Dated 2026-12-23. Two labs, both pinned at e1a91f2ac7, run after the public
ideate verdicts of the same day on agents that cannot be spoofed
(dcn-2612231256562822) and on records beside code comments
(dcn-2612231256582262). Their evidence stays on the machine that ran them, in
lab-261223120902-e1a91f2 and lab-261223120903-e1a91f2. The figures are from one
account's sessions, runs and receipts.

## Can a review be traced to its reviewer?

- **An edited role file goes unnoticed.** A line added to the installed
  `agents/ruthless-reviewer.md` reached the reviewer both on abcd's own launch
  path and through the host, and nothing said so.
- **A project file can take a bare role name, not a qualified one.** With a
  project agent file of the same name present, `ruthless-reviewer` ran the
  project's text and `abcd:ruthless-reviewer` ran abcd's. One session per form,
  on host version 2.1.357.
- **A review nobody made is accepted.** Two returns written by hand, each stating
  that no reviewer had run, went on record as a passing pair.
- **The evidence to trace a review already exists for most loop reviews.** Of 114
  reviews the loop recorded, 112 match a session of the right role that wrote the
  same verdict on the same commit. Of 186 recorded by hand, 81 match a shipped
  role, 46 a general-purpose agent and 59 no session. A match can also fail for an
  honest reason: a pruned transcript, or a review made under another account.
- **The last message is not enough.** Reading only a reviewer's final message
  traces 65 of the 114 and 53 of the 186 to a shipped role. All of this was read
  from finished transcripts, not from what a stop event hands over.
- **A digest check raises no false alarm on ordinary installs.** All 54 installed
  role files of three releases equal the file at the release's tag.

## Do the records cited beside code help a reviewer?

Eight small changes were written against real code: six break a ruling that a
comment in the changed file cites, two are sound, and three of the six also carry
an unrelated defect. Each went to a fresh reviewer three ways, 24 reviews in all,
with one model. The six breaching changes are kept in
`2026-12-23-cited-records-cases/`. The answers were scored against a key written first, before the
scorer read which arm was which. The second arm was told to read every record,
1 to 10 of them; the third to open a whole one where the change touched it.

| What the reviewer had | Breaches found | Unrelated defects found | Findings on sound changes |
|---|---|---|---|
| The change alone | 0 of 6 | 3 of 3 | 0 of 2 |
| The change and the cited records, whole | 6 of 6 | 3 of 3 | 0 of 2 |
| The same, with a short extract of each ruling | 6 of 6 | 3 of 3 | 0 of 2 |

- Two of the six breaches were passed outright by the reviewer without records.
- 14 of the 16 reviewers handed records opened them. The third arm also held the
  whole records, so the trial cannot say that an extract alone would do. An
  extract cut by machine at 150 words kept the broken rule in only 3 of the 6.
- Each cell was run once, the breaches were planted, and two sound changes are too
  few to show a small harm. The direction is clear; the size is not.

A second trial the same day tried the list the intent plans rather than whole
records handed over: the same eight changes, each with a list of 20 records, one
line each, that a reviewer opens as it judges fit. In one arm the records cited
where the change edits came first, marked to read whole. The other was built to
fail: nothing marked, no order, and the broken record 3rd to 20th.

| List | Breaches found | Unrelated defects found | Findings on sound changes |
|---|---|---|---|
| Marked and in order | 6 of 6 | 3 of 3 | 0 of 2, one nitpick |
| Unmarked, in no order | 6 of 6 | 3 of 3 | 0 of 2 |

- The reviewers read a median of about 2,000 words (506 to 12,488) from lists of
  10,369 to 88,414, and read the broken record whole in 11 of the 12.
- The marking made no difference here. By the rule planned, four of the six
  broken records belong in the first group; the trial put a fifth there by
  misjudging an added function.
- Each list was filled to 20 with records cited further off than a real list's,
  each cell was run once, and the scorer knew which arm was which.

How much there is to hand over, over the last 60 merged changes to production Go:
a median of 2 records cited in the changed lines and 12.5 in or on the
declarations a change touches (38 at the 90th percentile, 111 at most), 18,545 words whole (86,007 at the 90th
percentile). In 51 of the 60, one was cited nearby that no commit of the change
named.

How sound the citations are: production Go cites 2,043 records 6,389 times. 19 of
the records are superseded, at 58 to 68 places depending on whether a repeated id
on one line counts. Read by hand, 40 of the 58 rest on 13 records as if they
still held; the others are examples of an id's shape, lineage, or name the
successor. `internal/core/reading/scope.go` gives adr-58 as its ground, and
adr-58 is superseded. Whether each rule lives on in its successor was not checked
for all 40.
