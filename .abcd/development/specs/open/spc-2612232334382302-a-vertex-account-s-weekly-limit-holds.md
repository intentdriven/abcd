---
id: spc-2612232334382302
slug: a-vertex-account-s-weekly-limit-holds
intent: itd-2612232132490271
origin: researcher-authored
production_mode: hand-written
---
# A Vertex account's spending limit holds every paid call abcd makes on it

## Summary

Delivers itd-2612232132490271: every paid call abcd makes on a Vertex account whose
block names a key is held to the person's day, week and month limits before anything
is sent. A call that does not fit is refused by name, and the work that asked for it
waits.

**Scope.** The single calls abcd makes itself, connect's verification and the
credential check among them. A runner's launch is held by itd-2612161413391767, which
this intent blocks. Metered blocks of any other api kind keep the rule they have, and
enforcing it for them stays with iss-2612181504252516. A Vertex block that names no
key sends its calls as today.

**What stays the person's.** They have answered the intent's first question: an
account with no weekly limit is refused, and no default ships (dcn-2612241345359580). Nothing in
this spec settles any spending figure, what they accept about where a key
can be read, or the live observation the intent leaves to them. No lane waits for one.

**Proof.** Offline, with fixed clocks and a stub in the provider's place. No lane
makes a live call or is handed a key.

### The approach, by package

- **`internal/core/spendlimit`, the ledger.**
  - *Files.* For a Vertex block at one of Google's own addresses, one file for each key, `spend/key-<name>.jsonl`, the name being the HMAC-SHA256
    of the key, in hex, under a random value made once for this account and kept in the
    owner-only `spend/` folder (dcn-2612240006478410). The bare digest stays in the entries
    alone (dcn-2612230127436092). The name is longer than any block's name may be, so the
    two kinds of file never meet.
  - *The random value* comes from the operating system's random source, is at least 32
    bytes, is kept under a name that does not end in `.jsonl`, and is never shown. One
    that cannot be read refuses, as a ledger that cannot be read does. One that is gone is
    made again, and the older files are still known by the digest in their entries. While
    a key's file cannot be read and the random value is newer than that file, or was made
    again while there was a key's file already, which its own file then says, the call is
    refused, since the file could be the caller's own (criterion 3; dcn-2612241523037372).
    A call that names a key and keeps no key's file makes no random value, and while there
    is none it is refused in the same way where a key's file cannot be read.
  - *Files under a block's name* stay for what the ledger is asked for by block alone: a
    block that names no key; a metered block of another api kind; and, until step 2 lands,
    a Vertex block that names a key, where a caller asks for it so. A call that names a key
    on a metered block of another api kind is kept there too, marked as having passed the
    gate (dcn-2612241523037372). A call that passes the
    gate on a block at one of Google's own addresses writes to its key's file alone and
    still reads its block's older one.
  - *A gateway's address* is any host that is not one of Google's own for Vertex, global,
    regional or multi-region. An address counts as Google's own only where its host, after
    the clean-up `ValidateBaseURL` already does, matches the global, a regional or a
    multi-region form exactly; every other host is a gateway's. This spec settles that. The
    function that tells them apart stands beside the host rules in
    `internal/adapter/vertexai/client.go`.
  - *A block at a gateway's address* that names a key has its entries in the file under its
    own name. They hold what a key's file holds but for the digest, and nothing made from
    its key is written for a call on it, with a test (dcn-2612241345353899). Such an entry says that it
    passed the gate, so one whose key was never released is charged nothing when its
    process is gone, as in a key's file; one made by block alone keeps its own rule. A
    torn line there, or a file there that cannot be read, refuses the calls of that block
    and of every block found to share its key.
  - *What binds an entry made by block alone, after step 1.* It names its owner and holds
    no digest. The lock, the clock, the date check, the periods, the rounding and the fold
    are those of a key's file, and it is held to its block's weekly limit as today. One
    left open by a process that is gone is charged its whole ceiling, never nothing. A torn
    line in a block's file refuses that block's calls.
  - *An open entry that names no owner*, as the landed ledger writes them, counts in the
    periods it was made in and in no later one. The intent says that an old open
    entry stays. For one with no owner this spec settles it more narrowly, since nothing
    can ever show that its run has ended.
  - *An entry* gains the key's digest, on a block at one of Google's own addresses, the block, when it was opened and settled, the
    longest its call can last, its owning process, whether the key was released, and
    its kind of charge: priced from a reply, or charged whole. Where a ledger line has the
    members `block` and `key_sha256`, they keep their names and types for as long as an
    abcd that reads them is supported (dcn-2612241351576749).
  - *What counts.* Under one lock, a reservation reads every file. An entry counts
    where its key or its block is the caller's, or its block is one the gate found to share
    the caller's key. The digest of the caller's key is worked out in the process for a
    block at any address, and is written nowhere for one at a gateway's, so a call there
    counts every entry that holds the digest too. A block keeps what it spent on a replaced
    key, and a renamed block at one of Google's own addresses keeps its spend. The entries of
    a block at a gateway's address stay under its name: a new name starts with none, and once
    its key is replaced or it is removed, what it spent on that key counts for no other block;
    the screens say so (dcn-2612241345353899). The caller's own key file is the one its key names, and any other
    whose entries hold its key's digest; a torn line there, or a file there that cannot be
    read, refuses the call. In another key's file that holds an entry of the caller's
    block, the lines that can be read count and abcd warns. A whole line in any key's file,
    one that is valid JSON, that is no entry and names the caller's block or key refuses
    the call (dcn-2612241351576749). Another key's file that cannot be opened or parsed
    refuses calls on its own key alone, and abcd warns, but for the case of a random value
    newer than it or made again, above, and for a whole line found there that names the caller. Any other torn line in another
    key's file changes nothing for this call. What a line of a block's own file says binds
    that block, and at a gateway's address the blocks found to share its key, and no other.
  - *Periods.* The UTC day, week from Monday, and month. Settled entries fold by the
    hour they were opened and the hour they were settled, apart by key, block and kind
    of charge. Every period starts on an hour, so folding loses none of its spend. An
    open entry is never folded and never dropped.
  - *A process that is gone.* An owner is its process id and start time, read with
    `internal/core/machineload` as the load gate reads its holders. Where the process
    table cannot be read, the owner counts as alive and its reservation stays.
- **`internal/core/spendlimit`, the rate table.** A data file built into the binary,
  `rates.json`, read strictly behind one lookup. As data, the same file can be read
  from a tree being cut. The table's read date is the latest day on which any page of any
  entry was read; an entry's own age runs from its oldest page (dcn-2612241523037372). The newest read date any abcd has priced with is kept in
  `spend/`, under a name that does not end in `.jsonl`; one that cannot be read refuses,
  as the random value does. The guard already refuses an agent's writes to that folder.
  Where the pricing page lists more than one price for a model by location, the entry
  takes the higher for each kind (dcn-2612250452019061).
- **`internal/core/oracle`, the settings.** A top-level `spending` block, keyed by the
  provider block's name, holds `daily_limit_usd`, `weekly_limit_usd`,
  `monthly_limit_usd` and `run_limit_usd`.
  - The figure in force is worked out once, where the configuration is read: for the
    week, the lower of the one in `spending` and one still in the provider block.
    `Provider.WeeklyLimitUSD` holds the result, and the screens, the gate and the
    ledger all read it there. Where either of the two cannot be used, the week's figure is
    unusable, whatever the other says, and the refusal names the place of the bad one.
  - An entry with a member abcd does not know is unusable whole, as a figure that cannot be
    used is, and the refusal names the member, with a test.
  - A figure that cannot be used is kept as unusable, with its setting's name. It does
    not fail the whole read, as it did before step 1. Between the two steps no call of this intent
    is refused for it; a caller that reserves by block is refused by the ledger. Once the
    gate stands, a call on a Vertex block that names a key is refused for it. On a metered
    block of another api kind nothing refuses until iss-2612181504252516 is built, and on a
    Vertex block that names no key nothing ever does, since no limit holds it. The screens show it as unusable on every block
    (dcn-2612240948288905).
- **`internal/core/oracle`, the gate.** The package declares an interface, since
  `spendlimit` imports `oracle`; the ledger implements it and the front door passes it
  in. The one place that asks it is `complete`, which every single call and connect's
  own check pass, connect's without going through `Call`.
  - `complete` takes the gate as an argument. `Call` passes the one its configuration
    was given. With none, a call on a Vertex block that names a key is refused before
    the adapter is opened.
  - The order is: reserve, record the key as released, open the adapter, send, settle.
    The record of the key's release is written through the ledger's own synced writer
    before the adapter is opened. Recording the release fails where the ledger no longer holds
    the reservation open, and then nothing is sent. A settlement that finds it closed is
    refused, and the charge stands as the ledger has it.
  - `pickModel` in `internal/core/oracle/connect.go` opens a client with the key today, to
    learn whether its kind lists models. The kind says so itself instead, so a first
    connect that names no model opens none for a Vertex block. `ProbeLocal` in
    `internal/core/oracle/localpin.go` opens a client for a pinned block before it learns
    whether the kind has a local probe. A Vertex block can hold no pin today
    (`internal/core/oracle/kinds.go`), so none is opened for one now; the order would open
    one if it could, so the kind is refused first and the boundary test holds by
    construction.
- **Blocks that share a key.** Two credential names can hold one key, so names are not
  compared. For each other Vertex block that names a key and either sets a figure
  or is at a gateway's address, the gate resolves the key in this process and compares. Where they match, that
  block's entries and caps count too (dcn-2612241345353899), whether or not it ever made a call, and a figure of its own that cannot
  be used refuses the call. An entry that holds the digest of the caller's key needs no
  comparison: it counts even where the block that made it is passed over. Blocks of another api kind are outside this intent, and their
  keys are not read (dcn-2612240006477786), so what goes out on the same credential
  through one of them is not counted, and the screens say so.
  - Each other block's key is resolved once in a process, and only its digest is held
    after that, so a key replaced while a process runs is seen by the next one.
  - A credential that is not set in this process is passed over, so the lower cap of a
    block whose variable is missing here does not apply here, and at a gateway's address
    its spend does not count here either. abcd warns, naming that
    block, once in a process (dcn-2612240948288905).
  - One that cannot be read for any other reason, or not before the call's own time runs
    out, refuses the call, naming the block, since its cap could be the lower one.
  - No other block's key or digest is written down, and none is placed in an error, a
    receipt or a screen, with a test.
- **The adapters** (`internal/adapter/modelapi`, `internal/adapter/vertexai`) tell the
  gate how a call ended as a value, never in an error's wording.
- **The pause.** The gate's refusal is an error of its own type, tested for before any
  fallback to the host.

### Which step covers each criterion

The criteria are numbered by their place in the intent.

| Criterion | Step 1 | Step 2 |
| --- | --- | --- |
| 1 the weekly limit, and none set | the figure, and what fits | a real call refused |
| 2 a figure that cannot be used | kept as unusable | the call it would hold refused |
| 3 a ledger that cannot be read | the ledger's refusal | a real call refused |
| 4 two calls at the same moment | whole | |
| 5 day and month caps | the caps | a real call refused |
| 6 a period that turns, and the clock | whole | |
| 7 every paid call reserves and settles | | whole |
| 8 nothing is sent without the gate | | whole |
| 9 what a call holds and is charged | | whole |
| 10 the cost on the receipt | | whole |
| 11 the first connect | | whole |
| 12 two blocks on one key, a renamed block, a replaced key | the entries that count | the caps of sharing blocks |
| 13 a block that names no key | | whole |
| 14 what the screens state | the figures, each named model's dates, the variable's name | what is set aside, charged and counted; the words "not yet enforced" come out |
| 15 a reservation whose process is gone | how it is charged | the key recorded as released |
| 16 the rate table | the table and its refusals | a reply that names another model |
| 17 pricing a reply | the pricing | the counts it is handed |
| 18 the person's own limits | whole | |
| 19 two accounts | their entries and torn lines | calls on both |
| 20 the pause | | whole |
| 21 the release's check of the table | whole | |
| 22 the `spending` block | the reader and the command | the refusal for an entry no block has, and the screens that name such an entry |
| 23 the weekly figure's move | whole | |

## Footprint

- packages: internal/adapter/modelapi, internal/adapter/vertexai, internal/core/credential/store.go, internal/core/decide/judge, internal/core/guard/spendstore.go, internal/core/guard/spendstore_test.go, internal/core/implement/loop/drain_decide.go, internal/core/implement/loop/drain_decide_test.go, internal/core/implement/loop/loop.go, internal/core/lab/pairs.go, internal/core/lab/pairs_test.go, internal/core/landreview, internal/core/launch/dryrun.go, internal/core/launch/dryrun_test.go, internal/core/launch/ratetable.go, internal/core/launch/ratetable_test.go, internal/core/lifeboat/retrospectives.go, internal/core/lifeboat/retrospectives_test.go, internal/core/oracle, internal/core/refusal, internal/core/spendlimit, internal/surface/cli/ahoy_connect.go, internal/surface/cli/ahoy_connect_back_test.go, internal/surface/cli/ahoy_connect_consent_test.go, internal/surface/cli/ahoy_connect_flow.go, internal/surface/cli/ahoy_connect_flow_test.go, internal/surface/cli/ahoy_connect_limit.go, internal/surface/cli/ahoy_connect_limit_test.go, internal/surface/cli/ahoy_connect_pty_test.go, internal/surface/cli/ahoy_connect_terminal_test.go, internal/surface/cli/ahoy_connect_vertex_test.go, internal/surface/cli/ahoy_connect_wizard.go, internal/surface/cli/ahoy_connect_wizard_test.go, internal/surface/cli/ahoy_credential.go, internal/surface/cli/ahoy_credential_test.go, internal/core/credential/external.go, internal/surface/cli/ask/loop.go, internal/surface/cli/ask/numbered.go, internal/surface/cli/ask/picker.go, internal/surface/cli/cli.go, internal/surface/cli/dispatch.go, internal/surface/cli/drain.go, internal/surface/cli/drain_drive.go, internal/surface/cli/embark_lessons.go, internal/surface/cli/embark_lessons_test.go, internal/surface/cli/land_review.go, internal/surface/cli/land_review_test.go, internal/surface/cli/launch_summary.go, internal/surface/cli/launch_summary_test.go, internal/surface/cli/rate_table.go, internal/surface/cli/rate_table_test.go, internal/surface/cli/ship.go, internal/surface/cli/terminal_writers_test.go, commands/ahoy.md, commands/guard.md, commands/launch.md, .abcd/development/brief/04-surfaces/01-ahoy.md, .abcd/development/brief/04-surfaces/04-launch.md, .abcd/development/brief/04-surfaces/17-guard.md, .abcd/development/brief/05-internals/02-adapters.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/release/surface.json, docs/reference/cli/commands.md, docs/reference/cli/commands/ahoy.json
- tests: internal/adapter/modelapi/wire_test.go, internal/adapter/vertexai/client_test.go, internal/adapter/vertexai/stream_test.go, internal/core/decide/judge/judge_test.go, internal/core/guard/spendstore_test.go, internal/core/implement/loop/drain_decide_test.go, internal/core/lab/pairs_test.go, internal/core/launch/dryrun_test.go, internal/core/launch/ratetable_test.go, internal/core/lifeboat/retrospectives_test.go, internal/core/oracle/call_test.go, internal/core/oracle/config_test.go, internal/core/oracle/connect_vertex_test.go, internal/core/oracle/dispatch_test.go, internal/core/oracle/gate_test.go, internal/core/oracle/uses_undo_test.go, internal/core/oracle/vertex_test.go, internal/core/oracle/weekly_limit_test.go, internal/core/spendlimit/gate_test.go, internal/core/spendlimit/owner_test.go, internal/core/spendlimit/periods_test.go, internal/core/spendlimit/rates_test.go, internal/core/spendlimit/spendlimit_bound_test.go, internal/core/spendlimit/spendlimit_kind_test.go, internal/core/spendlimit/spendlimit_reserve_test.go, internal/core/spendlimit/spendlimit_test.go, internal/surface/cli/ahoy_connect_back_test.go, internal/surface/cli/ahoy_connect_limit_test.go, internal/surface/cli/ahoy_connect_vertex_test.go, internal/surface/cli/ahoy_credential_test.go, internal/surface/cli/embark_lessons_test.go, internal/surface/cli/land_review_test.go, internal/surface/cli/launch_summary_test.go, internal/surface/cli/rate_table_test.go, internal/core/oracle/connect_test.go, internal/core/oracle/home_link_test.go, internal/surface/cli/ahoy_connect_envname_test.go, internal/surface/cli/ahoy_connect_pty_test.go, internal/surface/cli/ahoy_connect_terminal_test.go, internal/surface/cli/ask/pty_test.go, internal/surface/cli/ask/typed_test.go, internal/surface/cli/ask/withhold_pty_test.go, internal/surface/cli/terminal_writers_test.go

## Steps

1. The landed spending ledger changes: it counts by key, over three periods, from a dated price table
   - needs: none
   - packages: internal/adapter/vertexai, internal/core/spendlimit, internal/core/oracle, internal/core/credential/store.go, internal/core/refusal, internal/core/launch/dryrun.go, internal/core/launch/dryrun_test.go, internal/core/launch/ratetable.go, internal/core/launch/ratetable_test.go, internal/core/credential/external.go, internal/surface/cli/ask/loop.go, internal/surface/cli/ask/numbered.go, internal/surface/cli/ask/picker.go, internal/surface/cli/cli.go, internal/surface/cli/rate_table.go, internal/surface/cli/rate_table_test.go, internal/surface/cli/ahoy_connect.go, internal/surface/cli/ahoy_connect_flow.go, internal/surface/cli/ahoy_connect_limit.go, internal/surface/cli/ahoy_connect_limit_test.go, internal/surface/cli/ahoy_connect_wizard.go, internal/surface/cli/ahoy_connect_back_test.go, internal/surface/cli/ahoy_connect_vertex_test.go, internal/surface/cli/ahoy_connect_pty_test.go, internal/surface/cli/ahoy_connect_terminal_test.go, internal/surface/cli/ship.go, internal/surface/cli/launch_summary.go, internal/surface/cli/launch_summary_test.go, internal/surface/cli/terminal_writers_test.go, commands/ahoy.md, commands/launch.md, .abcd/development/brief/04-surfaces/01-ahoy.md, .abcd/development/brief/04-surfaces/04-launch.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/release/surface.json, docs/reference/cli/commands.md, docs/reference/cli/commands/ahoy.json
   - tests: internal/adapter/vertexai/client_test.go, internal/core/spendlimit/spendlimit_test.go, internal/core/spendlimit/spendlimit_reserve_test.go, internal/core/spendlimit/spendlimit_bound_test.go, internal/core/spendlimit/spendlimit_kind_test.go, internal/core/spendlimit/periods_test.go, internal/core/spendlimit/owner_test.go, internal/core/spendlimit/rates_test.go, internal/core/oracle/config_test.go, internal/core/oracle/weekly_limit_test.go, internal/core/oracle/uses_undo_test.go, internal/core/launch/ratetable_test.go, internal/core/launch/dryrun_test.go, internal/surface/cli/ahoy_connect_limit_test.go, internal/surface/cli/ahoy_connect_back_test.go, internal/surface/cli/ahoy_connect_vertex_test.go, internal/surface/cli/rate_table_test.go, internal/surface/cli/launch_summary_test.go, internal/core/oracle/connect_test.go, internal/core/oracle/home_link_test.go, internal/surface/cli/ahoy_connect_envname_test.go, internal/surface/cli/ahoy_connect_pty_test.go, internal/surface/cli/ahoy_connect_terminal_test.go, internal/surface/cli/ask/pty_test.go, internal/surface/cli/ask/typed_test.go, internal/surface/cli/ask/withhold_pty_test.go, internal/surface/cli/terminal_writers_test.go
   - The title keeps its first five words: the landing puts it in the pull request, which is how the peer is told of the change (`prTitle` and `prBody` in `internal/core/implement/loop/land.go`; dcn-2612232301511708).
   - The ledger, with a test of each:
     - the clock is read once, under the lock, where `mutate` reads it before;
     - an open entry in a key's file stays however old it is, and counts in every period it was open in; a settled one is charged in full to each;
     - a reservation is checked against every period from its start to its start plus the longest its caller says the call can last;
     - a record dated more than five minutes ahead refuses, naming it, where the week's sum skips it today; so does a clock earlier than the table's read date;
     - amounts round up to a whole micro-dollar, where `micro` rounds to the nearest;
     - a reservation that would fit but for others still open is refused as held by them, a message apart from a cap reached;
     - an abandoned reservation is charged whole, or nothing where it was made for a key that was never recorded as released, a record written through the ledger's own synced writer before the adapter is opened; one made by block alone is always charged whole;
     - two reservations at one moment, from two processes, never pass what is left;
     - no file name, refusal, screen, JSON or receipt holds a key's bare digest or the account's random value, and nothing made from its key is written for a call on a block at a gateway's address, tested with no block of Google's own on that key;
     - a key's file that cannot be read refuses calls on its own key and only warns on another's, and refuses both where the random value is newer than the file or was made again while there was a key's file already (dcn-2612241523037372);
     - a whole line that is no entry refuses the calls of the block or the key it names, in any key's file, and one in a block's own file refuses that block alone (`TestALineThatSaysWhoseItIsRefusesThatAccountInAKeysFile`, `TestALineThatNamesOnlyTheKeyRefusesTheCallsOfThatKey`);
     - a call recorded by block alone, on a metered block of another api kind, still lands in that block's own file, and so does one there that names a key, marked as having passed the gate, with nothing made from its key written (dcn-2612241523037372).
   - Kept as they are: `TestAPerTokenBlockWithALimitIsHeldToIt`, but for its check that the figure is no default, a field that goes with the default, and `TestAKeylessBlockSpendsNothingAndAnUnknownOneIsRefused`.
   - Rewritten, since they pin the old rules: `TestFutureEntriesDoNotCountThisWeek` (renamed `TestAnEntryAheadOfTheClockRefusesAndCountsOnceTheClockPassesIt`, since its old name states the old rule), `TestAnOpenReservationOfACrashedRunStillCountsAtItsCeiling`, `TestAReservationFoldsWithTheWeekOnceSettledAndStaysBounded`, `TestSpendOfAnEarlierWeekDoesNotCount`, `TestEachBlockHasItsOwnLedger` and `TestOldEntriesAreDroppedOnRecord`; and, since a refusal in each names the setting's old place, `TestReserveFitsAgainstWhatIsLeftOfTheWeek` and `TestCheckPassesBelowTheLimitAndRefusesAtIt`. `TestOnlyAVertexBlockHasTheDefault` becomes a test that an account with no weekly limit is refused whatever its kind; `TestLimitDefaultsToOneDollar` and `TestCheckWithTheDefaultNamesTheDefault`, which only pin the default, are removed. `TestTheRefusalForNoWeeklyLimitNamesAStepThatHelps` is new.
   - The rate table:
     - every price comes from Google Cloud's public pricing page for generative AI on Vertex AI, the page the intent's SOTA section links under pricing, and from nowhere else. That page gives no model id, input window, largest output, kind of name or thinking rule, so those come from the provider's own pages for each model, its page of model versions and its guide to thinking, and from nothing else (dcn-2612240948288905). The lane reads them on the day it builds. Each entry names every page it rests on with the day it was read, and its age runs from the oldest of those days. The reading is an ordinary page read: no paid call, no key and no project;
     - where the pricing page lists more than one price for a model by location, the entry takes the higher for each kind. Every entry says, in a member of its own, whether the pricing page gives one price for the model or several by location, and, where several, names each of them for each kind, in every tier the entry holds and, where the entry carries an announced change, for the prices before and after it. The table's test refuses an entry without that member, and one whose price for a kind is below the highest it names, holding the prices before and after an announced change alike, each against the highest named for it; that the page was read right rests on the second reader (dcn-2612250452019061);
     - a second reader checks every entry before the step lands: a separate reader, started fresh, who has not seen the builder's figures. It reads the same pages on the same day, writes down its own figures for the named models, and only then are the two sets compared, field by field. Any difference is settled from the pages and never by taking one side's figure, and the reader's list is kept with the run's reviews;
     - a lane or a reader that cannot read one of the pages hands back, and never fills an entry from memory;
     - each entry says whether its name is a fixed version or a preview: a preview where the provider labels it one, a fixed version where the page of model versions lists it as generally available, and no entry where it is neither; an alias or a latest name is refused, and a class equivalent of dcn-2612181505265063 so refused is named with the name that replaces it;
     - the table carries every model the connect prompt suggests and every class equivalent of dcn-2612181505265063 that the pricing page lists with a price. An equivalent with no entry is named in the data file with its reason, that the pricing page gives it no price or that its name is refused, and a test in `internal/surface/cli`, which holds the prompt's text, fails where a suggested model has no entry, one in `internal/core/spendlimit` where an equivalent has neither an entry nor a reason;
     - an abcd whose table is older than the newest one that has priced on this machine prices nothing, naming the date.
   - Pricing a reply (criterion 17; dcn-2612232234116051, dcn-2612232301502450, dcn-2612232319416339):
     - where the reply to a single call gives a total, output and reasoning together are priced at no fewer tokens than that total less the prompt, whatever other count it gives or leaves out;
     - a reasoning count is priced at the output rate, with or without an output count; an output count the adapter hands on holds the reasoning already, so the two are never added, and the larger is priced;
     - with no reasoning count, on a model the table marks as thinking, reasoning is priced as the output limit the reservation counted, and any thinking it counted beside that limit, less the reported output, unless the reply came from the provider itself and gives a total; a gateway's reply and a launch's step keep that fill. A model not marked as thinking has no fill, with a test of both kinds;
     - the test row, for the provider and for a gateway, is a prompt count, a reasoning count and a total with no output count, which `readUsage` in `internal/adapter/vertexai/stream.go` hands on with the output left empty.
   - The setting command:
     - `abcd ahoy connect <provider>` gains `--daily-limit`, `--monthly-limit` and `--run-limit`, each a figure or `default` to clear it, refused off a terminal as `--weekly-limit` is (adr-42), and the refusal's explanation in `internal/core/refusal/codes_ahoy.go`, which names the flags held to a terminal, names these too;
     - for an entry that names no block, `--limits-to <provider>` moves it and `--clear-limits` takes it out, given with the entry's own name and held to a terminal in the same way; neither starts a setup, and a move onto a provider that has an entry is refused, naming both, so no figure the person set is replaced;
     - a `spending` block in a repository's configuration refuses the read, naming the key and the person's own file, as a provider block there does;
     - an entry with a member abcd does not know cannot be used, and refuses the calls it would hold, naming the member (dcn-2612241523037372).
   - The weekly figure's move, for a block of any api kind (criterion 23; dcn-2612232319416339):
     - `editMachineOracle` in `internal/core/oracle/connect.go`, which hands its edit the `oracle` object alone, is widened to hand on both blocks, and every write of the figure takes the old one out in the same locked write: a new figure, a removal, connect's first write and the same figure given again;
     - a typed or flagged figure is written whenever one still stands in the provider block, whatever it equals, so the check that skips an unchanged figure looks at both places. Tests: one write that reaches both blocks; and, with 20 in the new place and 5 in the old, none left in the old after a raise, after a removal and after 5 given again;
     - `UndoConnect` in `internal/core/oracle/uses.go`, which takes back the block a setup wrote, puts the `spending` entry of that name back as the run found it, in the same locked write: for a new name, none. Test: a setup given a figure, taken back at the uses step, leaves no entry behind, and one that stood before the run stands again;
     - keep is not a write. In `setLimitOnly` (`internal/surface/cli/ahoy_connect_limit.go`) a kept figure and a typed one become the same value before the check that skips an unchanged one, so the answer carries whether it was typed or kept, and a keep returns before that check. Test: with 20 in the new place and 5 in the old, a keep writes nothing and both stand;
     - test of the lower of two: with 20 in one place and 5 in the other, the figure the question offers, the figure the screen confirms and the figure the ledger holds a reservation to are all 5. With a figure that cannot be used in either place and 5 in the other, the week's figure is unusable and the ledger refuses a reservation against it, a row for each place;
     - `SettingKey` in `internal/core/spendlimit/spendlimit.go` names the new place, for every refusal that prints it and for the screens' own setting field;
     - the same change resolves iss-2612232204479969, unless a smaller change has moved the figure first under the same rule.
   - The screens say, wherever a limit is set, shown or said to be none, in text and JSON alike, only what is true with no gate: the figures; each named model's own read date, the oldest day one of its entry's pages was read; the day its entry stops and whether it is a preview; and, where the key is kept in an environment variable, that variable by name and never its value. Each says that the day, week and month figures are kept and not yet enforced, with a test. The run figure's line says that it is read and that no call is held by it yet, and stays until itd-2612161413391767 replaces it. No screen of this step says that a call is set aside, charged or counted, with a test.
   - The change carries `Refs:` for iss-2612181504252516 and no `Resolves:` for it.
   - The weekly default goes (criteria 1 and 18; dcn-2612241345359580): `DefaultWeeklyUSD`, its use in `internal/core/spendlimit`, and every line that states it in connect's screens, its JSON, its flags' help, `commands/ahoy.md` and the brief's two chapters on connect and on configuration (`04-surfaces/01-ahoy.md`, `05-internals/03-configuration.md`). A Vertex block with no weekly limit is shown as having none, as any other metered block is, and the ledger refuses a reservation on it, naming the command that sets one. `--weekly-limit default` still clears the figure and says that it leaves the account with none. Connect's question offers no figure of abcd's.
   - The release check:
     - a row beside the citation baseline's, measured by the front door from the tree's own `internal/core/spendlimit/rates.json` and handed to `internal/core/launch` as data, with nothing handed over for a tree that holds no table, whose row then says it is not armed;
     - it refuses a preview entry read more than 16 days before the cut and a fixed version's read more than 76, with a test on each side of both lines;
     - `abcd launch ship` refuses on that same row before it writes anything, and not only the preview of a cut: the ingest in `internal/surface/cli/ship.go` measures the table and refuses, with a test that a ship over a stale entry is refused, names the entry and leaves the tree as it was;
     - `commands/launch.md` gains the refresh: before each cut, and at least every 14 days, the session making it reads the pages again, each one an entry names, updates the table and its dates, and has a second reader check the change in the same way. The check holds the entries' dates and not that a page was read, and `commands/launch.md` says so.

2. The one gate that every paid call on a Vertex key passes
   - needs: 1
   - packages: internal/adapter/modelapi, internal/adapter/vertexai, internal/core/oracle, internal/core/spendlimit, internal/core/landreview, internal/core/decide/judge, internal/core/lab/pairs.go, internal/core/lab/pairs_test.go, internal/core/implement/loop/loop.go, internal/core/implement/loop/drain_decide.go, internal/core/implement/loop/drain_decide_test.go, internal/core/lifeboat/retrospectives.go, internal/core/lifeboat/retrospectives_test.go, internal/core/guard/spendstore.go, internal/core/guard/spendstore_test.go, internal/surface/cli/dispatch.go, internal/surface/cli/drain.go, internal/surface/cli/drain_drive.go, internal/surface/cli/land_review.go, internal/surface/cli/land_review_test.go, internal/surface/cli/embark_lessons.go, internal/surface/cli/embark_lessons_test.go, internal/surface/cli/ahoy_credential.go, internal/surface/cli/ahoy_credential_test.go, internal/surface/cli/ahoy_connect.go, internal/surface/cli/ahoy_connect_flow.go, internal/surface/cli/ahoy_connect_limit.go, internal/surface/cli/ahoy_connect_limit_test.go, internal/surface/cli/ahoy_connect_back_test.go, internal/surface/cli/ahoy_connect_consent_test.go, internal/surface/cli/ahoy_connect_flow_test.go, internal/surface/cli/ahoy_connect_wizard_test.go, internal/surface/cli/ahoy_connect_vertex_test.go, commands/ahoy.md, commands/guard.md, .abcd/development/brief/04-surfaces/01-ahoy.md, .abcd/development/brief/04-surfaces/17-guard.md, .abcd/development/brief/05-internals/02-adapters.md, .abcd/development/release/surface.json, docs/reference/cli/commands.md, docs/reference/cli/commands/ahoy.json
   - tests: internal/core/oracle/gate_test.go, internal/core/oracle/call_test.go, internal/core/oracle/dispatch_test.go, internal/core/oracle/connect_vertex_test.go, internal/core/oracle/vertex_test.go, internal/core/spendlimit/gate_test.go, internal/core/decide/judge/judge_test.go, internal/core/lab/pairs_test.go, internal/core/implement/loop/drain_decide_test.go, internal/core/lifeboat/retrospectives_test.go, internal/core/guard/spendstore_test.go, internal/adapter/vertexai/client_test.go, internal/adapter/vertexai/stream_test.go, internal/adapter/modelapi/wire_test.go, internal/surface/cli/ahoy_connect_limit_test.go, internal/surface/cli/ahoy_connect_vertex_test.go, internal/surface/cli/ahoy_credential_test.go, internal/surface/cli/embark_lessons_test.go, internal/surface/cli/land_review_test.go
   - The gate is asked in `complete` (`internal/core/oracle/call.go`) for a Vertex block that names a key, and for no other block. `LocalProviderKey` there gives no key for a Vertex block, with a test. A key that does not resolve refuses the call, as today.
   - What a reservation counts: the bytes of the instructions and the input, at the highest tier they can reach; the caller's `max_tokens`, else the entry's largest output; and, where the entry says that thinking does not count inside that limit, the most it lists. A model whose thinking has no listed bound is refused. The longest the call can last is the total limit its options set, else the adapter's own.
   - abcd adds no field to what it sends: a test compares the request the stub receives before and after the change (dcn-2612232204498047, which took the output limit of dcn-2612230204242482 off the wire).
   - Each request that reaches the adapter has its own reservation, a retry and connect's second check included, and is settled before the next one is made.
   - What a call is charged, with a test of each row (dcn-2612232234116051):
     - nothing, the reservation being released: no connection was made (`modelapi.ErrUnreachable`; `ErrNoAnswer` alone is not enough, since a check before the call may have connected), or a whole 4xx or 5xx reply with no usage, or abcd refused the call itself, the adapter refusing it before any request was made, a setting it cannot send among such refusals, with a test (dcn-2612232234116051, dcn-2612232301502450 and dcn-2612250452019061);
     - its own counts: an answer that arrived whole and names the model asked for, or that name followed only by a dated or numbered version, even where the caller's contract or an empty text then rejects it;
     - the whole reservation: every other ending, among them a call sent with no reply, a failed handshake, a redirect, a cancel or a deadline while connecting, a refusal or a stream cut off, no model or another one named, and no input count, or neither an output count nor a total.
   - What the adapters hand over as values: on a refusal, whether it came whole and whether it reported usage, where `failedStatus` in `internal/adapter/vertexai/client.go` puts the status back on a cut one today; and on an answer it rejects, the counts, the model named and whether a finish reason was read, where `admit` in `internal/adapter/vertexai/stream.go` returns an empty result today. And, as a value of its own, that the adapter refused a call before any request was made (dcn-2612250452019061).
   - Where the front door passes the gate in: its own steps (`internal/surface/cli/dispatch.go`), the provider reviewer (`internal/surface/cli/land_review.go`), embark's lessons (`internal/surface/cli/embark_lessons.go`), the drain, through the loop's options, since `loadDrainRouter` reads the configuration itself, connect, and the credential check, whose service the oracle package builds. `internal/core/credential` does not change in this step.
   - Where the provider reviewer has gained a ledger call of its own on a Vertex block before this step lands, this step removes it for a block that names a key, so one call is reserved once, and keeps it for a block that names none (dcn-2612230423138639).
   - The first connect hands the gate the block as it will be written, with the weekly figure given on the command, typed at connect's question, which moves before the check, or already kept under that name, so the call is held before any block exists. With none of these, and no block sharing the key that sets one, it sends nothing, writes no block and names the command that sets one, with a test of each, at a terminal and off one (dcn-2612241345359580). A block that names no key is checked as it is today. Connect refuses a model the table lacks before any call. A failed check keeps what it was charged and writes no block.
   - Blocks that share a key are found as the approach says, with tests of one key under two credential names, of two blocks at a gateway's address that share a key, whose spend adds up, of one at a gateway's address and one at Google's own, a call on each counting what the other spent, also where the one at Google's own sets no figure, was renamed, or has a credential that is not set, of a sharing block with no figure, of a sharing block's file that is torn and of one that cannot be read, each of which refuses, of an entry that passed the gate and one made by block alone in one file, both left by a process that is gone, of an address that spells one of Google's own hosts, of a host that merely contains one of Google's own forms, which is a gateway's, of a sharing block that never made a call, of a credential that is not set, of one that cannot be read, of a lookup that outlasts the call's time, which refuses, of a matching block whose own figure cannot be used, which refuses, and of a block of another api kind, whose key is never read. The lowest cap set for a period applies, a call is refused for want of a weekly limit only where none of the sharing blocks sets one, and a refusal names the block whose cap it is.
   - An entry of `spending` that names no block refuses every call on a keyed Vertex block with no entry of its own, naming the entry and the command that moves or clears it. A block with its own entry goes on (dcn-2612232234121708). For a block with no entry of its own, this refusal comes before the one for want of a weekly limit, with a test. Every screen that shows a limit, or says there is none, also names each such entry (dcn-2612250452019061).
   - The receipt of a keyed call records its cost in US dollars, not pinned for the reason `abcd_estimated`, a new reason in `internal/core/oracle/sides.go`, beside the priced model's own read date, the oldest day one of its entry's pages was read. A block that names no key keeps `not_reported`.
   - The pause, at every refusal of the gate (dcn-2612232204519727, dcn-2612232234140431). At a cap it is the rule in force when this lands (adr-2611011231015519), and no text promises that capped work never moves.
     - The judgement router returns the refusal and does not ask the host, and its receipt says paused, with the reason. A provider that was asked and did not answer still leaves the host to decide.
     - In shadow the host's judgement stands, and the pair is kept as not asked, a mark of its own in `internal/core/lab` beside the window's and the failed call's. Embark's shadow pass stops there, as it does at a failed call.
     - The drain's move ends naming the refusal, opens no lane on that issue, keeps no fallback receipt and does not mark the adapter as asked, so the next move asks it again.
     - Embark's ranking ends naming the refusal and how many lessons were scored. It writes no ranking, and the next run asks from the first lesson, so the scores already paid for are paid for again: that is this choice's cost, and keeping a part of a ranking is not built here.
     - A step of the front door and `abcd land review` refuse, exit 2, and record no answer and no review. `FellBack` never moves such a step to the host.
   - Tests that hold the boundary: a Vertex block that names a key has its adapter opened from `complete` alone, and a first connect with no model named still asks for one and opens nothing; the ledger's is the only implementation of the interface outside tests; a keyed Vertex call with no gate sends nothing; and abcd passes a key it resolved to no process it starts to do a role's work, by argument, by a variable it sets or by a file, while a variable the person keeps a key in is inherited as today.
   - Words that go in, wherever a limit is set, shown or said to be none, in text and JSON alike:
     - for a block that names no key, what criterion 13 lists: no limit holds its single calls, and nothing beside that reads as the limit holding them;
     - for a block that names a key and has no weekly limit, that its paid calls are refused until one is set, unless a block that shares its key sets one, which then holds it, and the command that sets it; connect's own line and what `--weekly-limit default` says take the same words;
     - for a block that names a key, the rest of criterion 14: what a call with no output limit of its own sets aside on each named model, what a reply with neither a reasoning count nor a total is charged there, and what is not counted, a price changed since a named model's own read date, the oldest day one of its entry's pages was read, spending on the key outside this ledger, a block of another api kind that names the same credential and the children that inherit the variable among them;
     - for a block at a gateway's address that names a key, the under-count, and that what it spent stays with its name, so a renamed block starts with none counted, even where it is given a figure of its own, and what it spent on a key counts for no other block once that key is replaced, in the store or for one process, or the block is removed. What a gateway bills for a call it refused is not counted, and they say that too. Each kind of address, as the approach settles them, has its test, one among them that a host merely containing one of Google's own forms is a gateway's.
   - Words that come out for a Vertex block that names a key, and stay for every other metered block with a test of both: that its figures are kept and not yet enforced (`notEnforced` in `internal/surface/cli/ahoy_connect_limit.go`). Corrected with them: the help of `--weekly-limit`, the package comment of `internal/core/spendlimit`, and the guard's reason for refusing a write to the ledger, in `internal/core/guard/spendstore.go` and on its two pages.
   - This is the change that first limits a shipped call. It captures an issue that names it, the under-count at a gateway and the block that names no key, and resolves it in the same change with impact breaking. It carries `Refs:` for iss-2612181504252516 and no `Resolves:` for it.

## Owed at the close

Neither holds a lane. The coordinator runs `abcd intent condition` for cond-2612081304328310 of itd-2612081243126597, narrowed and occasioned by this intent, right after the close that ships it, the first moment the command admits it. The live observation is the person's to run or decline, and the close does not wait for it.
