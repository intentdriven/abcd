---
id: itd-2612161124426010
slug: abcd-sizes-the-admission-of-each-heavy
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
related_intents: [itd-2610170634394993, itd-2610262127138979, itd-2611012048006057, itd-2701012030105732]
related_adrs: [adr-2610032150581128, adr-2611050740453233]
---

# abcd sizes each heavy job from one weighted slot pool

## Press Release

> abcd sizes the admission of each heavy job, a preflight, a race run or a narrow test run, at the moment it starts, from one weighted slot pool rather than fixed counts: it reads unprivileged stall signals (the memory-pressure level, Linux PSI where present, load) and the logged cost of its own recent runs, tells its own load from the machine's other load, routes every test command through that one gate, never rises above the person's own ceiling, and writes each change of size with its grounds. The open load-gate issues fold into this one intent, the precheck throughput major (iss-2612132133274076) among them, so a precheck on an idle machine takes several narrow slots at once. The name is not pace, which already means the model-budget working window. Reframed by the 13 December admission review; the person chose on 16 December to file it whole.
>
> Where more than one account uses a computer, the pool is the computer's. Long runs from all of them take their turns through abcd, each person's settings are kept to, free disk and memory count as much as the number of runs does, and nobody has to write to anybody to settle who goes next. abcd leaves other accounts' processes alone, and no account can shut the others out for good.

## Why This Matters

_Added on 2027-01-01 for the case of accounts that share a computer; what else this section should say is still to be written._

A long run started beside another can make both fail: for want of memory, of disk space or of time. Where the gate leaves a question open between accounts, the people or agents concerned can settle it only by writing to one another and remembering what was agreed, and an agreement of that kind binds nobody who did not read it.

### What holds between accounts today

- **Turns for whole runs.** The gate reads the process table, which shows every account's processes unless the system hides them (dcn-2612030653592610). A preflight, or a command run behind the gate's waiter, therefore takes a place that another account's run waits for (itd-2610262127138979). At one run at a time they take turns with no message.
- **Race runs** of different accounts go one at a time, apart from a narrow window.
- **Memory.** Both gates wait while pressure is at or above the floor the asking account set (itd-2611012048006057).
- **Disk.** The gate refuses a run while free space is under a floor (iss-2610281502581386).

### What is missing

- **One account's limits do not hold back another.** Each waiter judges by its own account's number of runs and floors, so an account that allows two starts a second run beside the run of an account that allows one.
- **A turn is not taken in one step between accounts.** Two waiters can find the same place free. A waiter started with a command looks once more and one of them stands back; a narrow window stays.
- **Nothing bounds how long one account keeps another waiting.** A process that has stopped working keeps its place while it lives (iss-2610262155232329). A run queued ahead that only its own account's stricter limit holds back delays every later one until it opens or gives up.
- **Disk is not waited for.** The floor is worked out from the asking account's own number of runs, and a run under it is refused, not given a later turn.
- **Some long runs take no turn.** A run started outside the gate is only named (iss-2611050840333155), and a run marked narrow holds no place among the whole runs however long it lasts.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

These cover only what sharing a computer between accounts adds, and they are proposals: none is confirmed, and no build is ordered. The criteria for sizing within one account are still to be written.

- **Given** two accounts on one computer, each set to one run at a time, whose people and agents have sent each other nothing, **when** both start a long run, **then** one runs, the other waits, and it starts by itself once the first has ended.
- **Given** an account set to one run at a time whose run holds the turn, **when** an account set to two asks for a turn, **then** it waits, and its waiting line says that another account's limit holds it.
- **Given** one free turn, **when** waiters of two accounts look for it at the same moment, **then** exactly one of them takes it.
- **Given** a run that holds a turn, **when** its process ends, in whatever way, **then** the turn is free at every account's next look, with nothing for a person to clear.
- **Given** an older waiter that only its own account's limits hold back, **when** a later waiter of another account meets every limit that applies to it, **then** the later one starts within a stated time and the older keeps its place.
- **Given** one account's run waiting for, passing or outlasting another's, **when** abcd acts on that, **then** it signals no process of the other account and changes none of its files or settings.
- **Given** another account's run holding a turn and too little free disk for it and a second one, **when** a run asks, **then** it waits and names the volume, the free space and the space needed; and where no run holds a turn, it is refused as it is today.
- **Given** memory pressure at or above the asking account's floor, **when** a run asks, whoever holds the turns, **then** it waits, as it does today.
- **Given** whatever makes a turn visible to another account, **when** it is examined, **then** it holds no sentence a person or an agent wrote, and abcd reads no byte of a file that another account can write unless a recorded exception allows it.

## Open Questions

- **How is a turn made visible to another account?** The rule that abcd reads no file another account can write (dcn-2610140000000004) binds here as it does for notes between a person's agents (itd-2701012030105732). The options:
  - *The process table alone, as today.* Nothing new to trust, and a holder's limits could travel in its arguments. Looking and taking remain two steps, and a system that hides other accounts' processes shows nothing.
  - *A lock the operating system keeps, on a file each account can open.* Taken in one step, given up when the holder's process ends, and carrying no text. It needs such a file, which abcd would open and never read, and someone has to decide whether the rule allows that or needs an exception, as the stop file does (adr-2611050740453233, still proposed).
  - *A counter the system kernel keeps and hands back when its holder exits.* No file at all. Its limits differ between macOS and Linux, and a count alone does not say whose runs hold the turns.
  - *A port on the computer's own loopback that the holder keeps bound.* Given up when the process ends, but it is a listener, and adr-2610032150581128 would have to be amended.
- **Whose limits bind a turn?** The strictest among those running and asking, as the criteria propose; each account's own only, as today; or a figure for the computer that every person using it has agreed to. Hangs on it: whether a person's setting means their own runs or the computer they share.
- **What ends the turn of a live run that has stopped working?** Only the end of its process, or also the others counting its place as free after a stated time with no work, which leaves the process alone. Hangs on it: whether the bound on shutting others out is met.
- **Which runs must take a turn?** Whether a narrow run that lasts hours, or a heavy job that is no test, such as a model served on the computer (iss-2612131735552461), needs one.
- **The order between accounts.** By when each waiter started, as today, or a share for each account, so that one with many runs queued does not take many turns in a row.

## Decisions

- 2027-01-01: the product thinker agreed that sharing a computer between accounts is filed; no order to build it has been given. It is added here and not filed as a second intent, because this draft already takes the load gate as one whole.

## Typed Links

- **rests on `itd-2610262127138979`** (a preflight waits as one whole run) and **`itd-2611012048006057`** (the gate waits for memory): what holds between accounts today rests on them.
- **`itd-2610170634394993`** (headless agents coordinate through the shared remote), neighbour: it promises each agent a share of the machine from abcd and no message, with the gate's slots as the budget (dcn-2610180720376153), for agents working one repository. This draft is about whose limits those slots obey between accounts.
- **`itd-2701012030105732`** (notes between a person's agents), neighbour: it meets the same owner-only rule. No turn is taken by note.
- Open records among those this draft folds in that bear on sharing: iss-2610262155232329 (an idle holder), iss-2612241043235799 (the disk floor cannot be raised for a while), iss-2612240840363326 (a pause for the whole computer) and iss-2612231149538121 (no order by length of run).

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
