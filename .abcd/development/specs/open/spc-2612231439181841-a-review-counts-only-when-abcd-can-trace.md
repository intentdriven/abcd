---
id: spc-2612231439181841
slug: a-review-counts-only-when-abcd-can-trace
intent: itd-2612231258056955
origin: researcher-authored
production_mode: hand-written
---
# a-review-counts-only-when-abcd-can-trace

## Summary

Each review on a landing receipt gains where it came from: started by abcd, reported by the host, or not traced. The host's report is kept when one of abcd's own reviewers finishes, a recorded return is matched to it, and on auto the merge gate counts only traced reviews by reviewers whose role file was not altered. The rule itself is adr-2612231300046742, proposed.

## Design

- **The digest table** is generated from `agents/*.md` into the binary and held by a check. One function answers matched, altered, or not compared with the reason; the last covers another plugin version and a source checkout. It compares the file on disk at the moment it looks, and every output says so in those terms: a file changed and restored between, or after the host loaded it, is not seen. A reviewer's role file abcd itself would send and finds altered is not sent, whichever reviewer role it is; other roles are untouched. The launch fails with the file and the repair named, and an unattended lane stops there as it does for any launch that failed, with no other reviewer put in its place.
- **The store of reviewers' runs** is a folder under abcd's home beside the launch ledger, one file per host agent run, written whole and renamed into place, under the ledger's retention. A second stop of the same agent rewrites its file. It holds the session, agent, role, model or unknown, the file comparison, the transcript's path, when the reviewer finished, whether the transcript ended on a whole message, and per commit the latest verdict with whether it was on the whole change or a later small one. It holds none of the reviewer's words.
- **What the stop hook reads.** Every message and every shell or file-write input the reviewer made, since a reviewer often writes its return through a shell command and states its verdict nowhere else. A long hexadecimal string is taken for a commit's name only where it names a commit of the repository, since a brief's digest is as long as a commit's name in a repository on SHA-256. Only `abcd:<reviewer role>` is kept.
- **Matching** happens when a return is recorded: commit and verdict, and the role where one is declared. Within one receipt one run stands behind one return, so two returns cannot rest on the same run. The roles matched, and counted towards the two, are the code reviewer and the security reviewer; a provider's review of the branch counts as a code reviewer's. The intent auditor's return gives results per criterion and no verdict on a commit, so it stays out of the receipt as it does today, and no other agent of abcd's is matched. Where more than one run fits a return, the newest whose file was not found altered is taken first, since it shows that an unaltered reviewer gave that verdict on that commit, and the receipt says how many fitted. Across recordings it does not bind: a return recorded again for the same commit, with a note added or not, is matched afresh and the receipt it replaces holds nothing back. Where nothing matches, abcd reads again the transcript of each shipped reviewer's run that ended after the commit was made and either has no verdict for that commit or was marked incomplete, at most five, newest first. That is the one trigger for a second reading: D4 states it, and the criterion on an incomplete transcript is one case of it.
- **The receipt** keeps, per review, role, model, source, the run it was matched to, the file comparison and the reason where it is not traced, under a new rule number, so an older receipt arms nothing and says what to do: record the pair again where a run is kept for its reviewers, and otherwise run the reviewers again, since no run can be kept afterwards. The store also keeps one line per return recorded by hand, traced or not and why, which is the count the intent's falsifier needs, since a receipt is replaced when a pair is recorded again.
- **A receipt recorded by hand is not undone by the loop.** Where the loop writes a lane's receipt over one that names the same commit, it keeps each review that counts and adds its own beside it; a passing hand-recorded review never replaces a failing one of the loop's. Each entry says who recorded it, and one return is held once however often the loop writes. Withdrawing the loop's own review (`voidOwnReview`), which today asks that the receipt hold its entries and nothing else, takes out every entry whose return is one of the lane's round, known by its digest as today, or is traced to a run of the lane's reviewers, whoever recorded it, and keeps the others; a receipt left with none is moved aside as now, and one that cannot be read to tell them apart is moved aside whole.
- **The check before a push** asks the same reader as the gate. On auto it refuses in the gate's own words when fewer than two reviews count, and names the push without a queue as the way to open the pull request for a person.
- **The loop asks the host for the right agent.** The reviewer's request, the step's output and the build and drain pages name `abcd:<role>`, since a general-purpose agent given the same brief leaves no trace.
- **A provider's review of a branch** (`abcd land review`) is recorded in the same store by the verb itself, when it writes the return: provider, model asked and reported, commit, verdict. The return is matched to that record as to any run. The header the verb writes keeps its one use, refusing two returns of one model as a pair, and proves nothing about origin.
- **When the rule starts.** The plugin's payload carries a line saying that its hooks keep reviewers' runs. The gate reads it from the installed plugin the host's own records name, never from a folder an environment variable points at. Older payload: judged as before, with the note. No plugin: only reviews abcd started count.
- **Impact.** The change narrows what arms a merge on auto, as an earlier change that made old receipts stop counting did (iss-2611060104145956), so the intent is marked breaking and step 6 adds the action the update names.

## Records this touches

The closing change resolves iss-2612170911461216, whose complaint is that a recorded file cannot be told from a reviewer's. It narrows iss-2611040337136199: the record keeps the model the transcript names, for shipped reviewers only. The question D9 leaves to the product thinker is written on iss-235, where the review verb will be built from.

## Steps

1. The table of role digests and its check
   - packages: internal/core/roledigest, internal/surface/cli, Makefile, .abcd/development/brief/05-internals
   - tests: the table equals the digests of the shipped role files; an edited role file with a stale table fails naming the file and the command; matched, altered and not compared are told apart, the last for another version and for a source checkout; an altered reviewer's file abcd reads to send is refused naming the file and the repair, and another role's is sent; a not-compared one is sent
   - needs: none
2. The store of reviewers' runs
   - packages: internal/core/reviewrun, internal/core/landreview, .abcd/development/brief/05-internals
   - tests: a second stop of one agent rewrites its file; two sessions ending at once both keep theirs; the latest verdict per commit is kept, with whole change or later small one; no reviewer text is stored; an unnamed model reads unknown; files age out with the launch ledger's retention; a provider's review of a branch keeps a record with its provider and models, and an unusable answer keeps none; a store that cannot be written is an error the caller can say; the store is in both copies of the brief's inventory of abcd's home
   - needs: none
3. The stop hook keeps a reviewer's run
   - packages: internal/surface/cli, internal/core/reviewrun, hooks, .abcd/development/brief/04-surfaces
   - tests: a stop by a qualified shipped reviewer keeps a record, by a bare name, a general-purpose agent or a project's agent none; a verdict stated only in a shell command's input is read; a 64-digit digest is not taken for a commit, and a 64-digit commit name of a SHA-256 repository is; an unreadable transcript and an unwritable store hold up neither the agent nor the session, the first recorded and the second said in one line; the payload says that its hooks keep runs
   - needs: 1, 2
4. Matching a return, and the receipt's new fields
   - packages: internal/core/landing, internal/core/reviewrun, internal/surface/cli, commands, .abcd/development/release/surface.json, docs/reference/cli, .abcd/development/brief/04-surfaces
   - tests: the stock call with no declaration traces an honest pair; a declared role narrows the match and the record's model wins; a run of the intent auditor or of another agent of abcd's is not matched; of an altered and an unaltered run that both fit, the unaltered is taken, and two unaltered runs after an altered one trace a pair; the number that fitted is said; no match, an earlier FIX FIRST, a small-change review claimed for the whole, and a second different return in one receipt on one run each read not traced with their reason; a pair recorded again stays traced, with a note added to one return too; every return recorded by hand adds one line to the count; a reviewer continued after its first stop, and one whose transcript was incomplete, are each found by the second reading; an altered role file is named with its repair; a session that kept no run is told that restarting may be needed; a provider's review of the branch reads as started by abcd, and a typed header with no record as not traced; the outputs of the land verb, the gate's note and the receipt say "reported by the host" and never proven, verified or secure; the review sheet is unchanged
   - needs: 2, 3
5. Loop receipts say where each review came from
   - packages: internal/core/implement/loop, internal/core/landing, commands, .abcd/development/brief/04-surfaces
   - tests: a runner's reviewer reads started by abcd, no role file handed over; a provider's reads started by abcd with its file's comparison; a host's is matched as a hand-recorded one is; a hand-recorded review that counts survives the loop's next gate ask for the same commit, and never replaces a failing one; two gate asks leave one entry per return; a withdrawal from a merged receipt removes the loop's pair, also where one of the two was recorded by hand first or where neither is traced, keeps the entries of other reviewers, and the gate then counts only those; one left with no entry, and one whose entries cannot be told apart, are moved aside whole; the reviewer's request, the step's output and the pages name abcd:<role>
   - needs: 1, 4
6. The merge gate and the push check count only traced reviews on auto
   - packages: internal/core/landing, internal/core/ahoy, internal/core/afterupdate, internal/surface/cli, commands, .abcd/development/brief/04-surfaces
   - tests: the decision table gains the auto rows: two that count arm, three with two that count arm, fewer arm nothing and name each; altered never counts, not compared and no role file do; a delta and its base are each held to two; an older receipt says to record again or, with no run kept, to run the reviewers again; the update names that action; an older installed plugin judges as before and says so, whatever an environment variable names; no plugin counts only reviews abcd started; the push check gives the gate's reason; human is unchanged for every row
   - needs: 4, 5

## Footprint

- packages: internal/core/roledigest, internal/core/reviewrun, internal/core/landreview, internal/core/landing, internal/core/implement/loop, internal/core/ahoy, internal/core/afterupdate, internal/surface/cli, hooks, commands, Makefile, docs/reference/cli, .abcd/development/release/surface.json, .abcd/development/brief/04-surfaces, .abcd/development/brief/05-internals
- tests: digest table and comparison tests; review-run store tests; stop-hook tests over recorded transcripts; landing match, receipt, push-check and decision-table tests; loop receipt tests
