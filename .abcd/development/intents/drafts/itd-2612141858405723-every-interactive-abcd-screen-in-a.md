---
id: itd-2612141858405723
slug: every-interactive-abcd-screen-in-a
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612141509467149]
severity: minor
origin: researcher-authored
production_mode: hand-written
related_intents: []
---

# Every interactive abcd screen in a terminal shares one look

## Press Release

> **Every question abcd asks at a terminal now looks and answers the same way.** Whether a person is connecting a model service, installing abcd in a repository, starting a drain, updating abcd or setting up an experiment, the screen opens with where they are, marks the row they are on with a yellow `›` instead of an inverted bar, and ends with one line that names the keys that work there, always starting with `ESC back`. ESC is the only way back, and going back keeps every answer that still holds. A wrong submit says what was wrong in one red line and leaves the screen as it was. A yes is always a key pressed after the question appeared, never one typed early or swept in with a paste. When abcd finishes, every line it prints starts at the left edge.

> Iris, a product thinker (they/them), learned the keys once, setting up an experiment, and found the same keys and the same look when they connected a model service the next day.

> Nia, a technical facilitator (they/them), reads the last screen of an install in their scrollback, and every line starts at the left edge.

## Why This Matters

On 14 Dec 2026 the product thinker approved the mock of the experiment command (itd-2612141509467149), and then asked for abcd's other interactive screens to follow the same look. Today each interactive command draws its questions its own way: the shared tick list marks the cursor with an inverted bar, ESC goes back on some lists and not on others, the key lines differ in wording and order or are missing, and several confirms are a bare `[y/N]` read a line at a time. A person who learns one screen does not know the next.

The experiment command already moves part of the look into the shared question package for every caller. This intent claims the rest: the parts that command does not need, and every other command converted to draw through the package.

## Mechanism

We expect one look across every interactive command because the rules live in the shared question package, `internal/surface/cli/ask`, and a command that draws through it cannot draw differently.

**What the experiment command brings** (itd-2612141509467149, its spec's step on the shared question code), for every caller of the package: the yellow pointer and label, the grey row that cannot be chosen, the pick-one and exactly-one lists, the key line, remembered answers, ESC and the interrupt, the hidden cursor, the return to the left edge, and the masking of escape sequences in text that is not the screen's own.

**What this intent adds to the package:** the shared confirm, the typed and hidden steps, the step header for any command, the whole-line forms, and the ASCII forms. Then it converts the commands below.

### Rules the product thinker approved

These are the rules of the approved experiment screens, carried over. "What It Looks Like" in that intent holds the screens in full.

- **Selector.** A yellow `›` before the cursor's row on every kind of list, its label yellow, its note grey; no inverted bar.
- **ESC is the only back.** No list has a Back row.
- **One key line per question screen,** starting with `ESC back`: `ESC back   ↑↓ choose   ENTER select` on a pick-one list, `ESC back   ↑↓ choose   SPACE select   ENTER done` on a tick list, and any further key named in the same form (`d details`, `←→ level`). The start confirm reads `ESC back   y start`, and only `y` or `Y` starts.
- **Two kinds of list.** A setting is a pick-one list; things are a tick list. Where exactly one thing is taken, SPACE moves the single `●`.
- **A wrong submit** redraws the same screen with one red `✗ <rule>` line above the question.
- **Going back keeps earlier answers:** the cursor starts on the remembered row and the ticks stay.
- **Header.** The command and version, then the steps on the chosen path as a grey tree, only the current step's value blue, later steps `·`.
- **Left edge, no cursor, only valid keys.** Every line starts at the margin, the terminal cursor is hidden while a screen is up and shown again on every way out, and a key with no meaning there does nothing and echoes nothing.
- **Colours.** Labels plain, explanations grey, errors red.

### Rules this draft adds, not yet confirmed

Agents wrote these to carry the look to screens the mock did not have. None has been put to the product thinker or the technical facilitator; planning walks each one.

1. **Every other confirm** reads `ESC back   y <verb>`, for example `y install`. `y` or `Y` acts; `n`, `N` and ESC do not, and `n` is not named on the line, as at the drive's start today. ENTER never says yes.
2. **An early key never answers.** Every confirm, in either form, and every list drawn with the arrow keys discards what was typed before it appeared and ignores ENTER for a moment after. The one-key confirm also ignores keys that arrive together, as a paste does. These are always on, never a choice of the caller. A question whose yes changes what runs on this computer, or spends, is always this confirm, wherever it is asked at a keyboard.
3. **Without a terminal** the shared confirm takes no yes: where the keyboard it would read is not a terminal it answers no and reads nothing, whatever the caller found. The commands whose pages speak of piped answers (`ahoy install`, `ahoy remote apply` and `site setup`) keep their own reader for them.
4. **What going back forgets.** An answer that rests on a changed step is asked again. A key, and a yes to replacing one, are never remembered, whatever changed.
5. **Typed steps.** The key line names the typing: `ESC back   type to answer   ENTER done`, or `ESC back   type to narrow   ↑↓ choose   ENTER select` on a list that narrows (itd-2610030810370060, criterion B6). The terminal cursor is visible there. In a narrowing list ESC first clears what is typed.
6. **Hidden steps.** A key, pasted or typed by hand, is never echoed, and never appears in the header, a `✗` line, the end screen or the scrollback. The header may say how many characters were entered.
7. **Text from outside is made safe by the package,** not by its callers: every string a caller supplies (a question, the confirm's included, a label, a note, a header value, a `✗` line) has its escape sequences and control characters masked before it is drawn.
8. **Leaving at the first step** ends with nothing done and exit 0, in a flow that acts only after its last answer. Where a command already documents another exit for a question left unanswered, it keeps it: 1 from `needs register` and `needs add --path`; 2 from `library add`, `session start`, `session setup` and `decide --reviewed`.
9. **Whole-line forms.** Under `TERM=dumb`, `ABCD_ACCESSIBLE`, `ACCESSIBLE` or `interview.list` set to numbered, confirms, tick lists and exactly-one lists are also asked as whole lines, without raw mode. The line form of the confirm takes only `y` or `yes` as a yes. Rule 2 holds there too, the drive's typed start included.
10. **The drive.** Its start question reads `ESC back   y start   ? plan`, and the lists on its board take the yellow `›`.
11. **ASCII forms:** `>` for `›`, `x` for `✗`, `[x]` and `[ ]` for `●` and `○`, `|-` and `` `- `` for the tree, `up/down` for `↑↓`.

### Commands to convert

Found by every caller of the shared question package and every place a command reads a key or a line from a terminal, on 14 Dec 2026:

- **`abcd ahoy connect`**: the wizard's lists and typed steps, the hidden key step, and the confirm before a saved key is replaced.
- **`abcd ahoy install`**: the drawn setup questions, the tool-install question among them, which becomes `y install`.
- **`abcd ahoy remote apply`**, **`abcd site setup`**, **`abcd session setup`**, **`abcd session blueprint`** and **`abcd session start`**: the same drawn setup questions as install. `session start` asks only where sign-in is not set up; `session page` asks nothing.
- **`abcd drain --drive`**: the start question and the selector on the board's lists.
- **`abcd update`**: the update confirm and the plugin-levelling confirm.
- **`abcd needs register`**, and **`abcd needs add`** with `--path`: the register confirm.
- **`abcd history ingest`**: the adopt confirm per project.
- **`abcd library add`**: the source class question.
- **`abcd intent interview`** and **`abcd reflect interview`**: the written interview's drawn questions.
- **`abcd decide --reviewed`**: the typed decision id.

`abcd start` asks nothing of its own, `abcd ahoy credential` takes its key only from a pipe, and `abcd ahoy connect --guide` reads no key, so none has a screen to convert.

## Scope Conditions

- **At a terminal** means what it means to each command now: every command keeps its own test of which streams must be terminals, and the look is drawn only where adr-49 allows decoration, with standard output a terminal too. Nobody gets a drawn screen who does not get a question today. Elsewhere a command keeps its plain output, its plain-line questions, its piped answers and its refusals.
- The numbered pick-one list stays as it is, its "Type a number…" hint included: it is how a screen reader is served (itd-2610030810370060, decision 3).
- Questions an agent puts inside a host session are drawn by the host and are out of scope.
- The drive's board, full view, look key, log and stop questions (itd-2611150636498012, itd-2612111629101711) keep their own layout, keys and key lines, each naming only keys that work there: the board at rest shows no ESC, and the stop question offers `ESC keep going`.

## Acceptance Criteria

"The commands" are those listed above, at a terminal as Scope Conditions has it. Except where a criterion names the drive, the drive's own screens are outside it.

- **Given** any list of the commands, **when** a person moves through it, **then** the cursor's row has a yellow `›`, a yellow label and a grey note, no row is inverted, no Back row is offered, and the terminal cursor is hidden unless the list narrows by typing.
- **Given** any question screen of the commands, **when** it is drawn, **then** it ends with exactly one key line, which starts with `ESC back` and has the wording its kind of question is given above.
- **Given** a typed step or a list that narrows, **when** the person types printable characters, **then** they appear in the answer or narrow the list, the terminal cursor is visible, and the key line names the typing.
- **Given** a hidden step, **when** a key is pasted or typed by hand, then refused, then entered again and accepted, **then** no part of it appears in anything the command writes to the terminal: not the header, a `✗` line, the end screen or the scrollback.
- **Given** a confirm, **when** the person presses `y` or `Y`, **then** it acts; **when** they press `n` or `N`, **then** it declines and nothing is done; **when** they press ENTER, **then** nothing changes.
- **Given** any confirm of the commands, in either form, the drive's typed start included, or any list drawn with the arrow keys, **when** `y` or ENTER was typed before it appeared, **then** it is still unanswered and nothing is done; and **given** a one-key confirm, **when** several characters with a `y` among them are pasted, **then** nothing is done.
- **Given** a question whose yes changes what runs on this computer, or spends, **when** it is asked at a keyboard, **then** it is the shared confirm.
- **Given** a keyboard that is not a terminal, **when** the shared confirm is called, **then** it answers no, and reads and draws nothing, whatever the caller found; only `ahoy install`, `ahoy remote apply` and `site setup` read piped answers, through their own reader.
- **Given** a tick list with a minimum, **when** the person presses ENTER with too few ticked, **then** the same screen is redrawn with one red `✗ <rule>` line above the question and nothing is submitted.
- **Given** a later step of a flow, **when** the person goes back, changes nothing and returns, **then** each answer is kept, with the cursor on its row and the ticks in place, except a key and a yes to replacing one, which are asked again.
- **Given** `ahoy connect` with a key entered, **when** the person goes back and changes the service's name, its address or where the key is kept, **then** the key and any yes to replacing a saved one are forgotten and asked again, and so is every other answer that rested on the changed step.
- **Given** the first step of a flow that acts only after its last answer, **when** the person presses ESC with nothing typed, **then** the command ends with nothing done and exit 0, or with the exit it documents for a question left unanswered: 1 from `needs register` and `needs add --path`; 2 from `library add`, `session start`, `session setup` and `decide --reviewed`.
- **Given** any question screen, **when** the person presses a key the screen does not take, **then** nothing changes and nothing is echoed. A screen takes the keys its key line names, `n` at a confirm, `?` where the question offers it, the paging keys and the keys between parts in a list, Backspace where typing is taken, and Ctrl-C and Ctrl-Z everywhere.
- **Given** a drive at a terminal whose keys it reads, **when** its start question is drawn, **then** the key line reads `ESC back   y start   ? plan`; and **when** its board, a stop question or its log is drawn, **then** its key line is the one it has today.
- **Given** a command that ends after a question screen, normally, on a refusal or on Ctrl-C (exit 130), **when** it writes its final lines, **then** the terminal's modes are as they were found, the cursor is visible, and every line starts at column 0.
- **Given** any string a caller supplies, the confirm's question included, holding an escape sequence or a control character, **when** the package draws it, **then** it is masked and moves and colours nothing, whether or not the caller cleaned it; the package's own tests assert this.
- **Given** `NO_COLOR`, **when** any of the screens is drawn, **then** no colour code is written and every mark and word is still there.
- **Given** a terminal without a UTF-8 locale, **when** any of the screens is drawn, **then** every mark has its ASCII form from rule 11, and the colours are unchanged.
- **Given** a setting that asks for the numbered list, **when** any of the commands asks a question, **then** a pick-one list is drawn and read as before, every other kind is asked and answered as whole lines, a confirm takes only `y` or `yes` as a yes, the terminal never enters raw mode and the cursor is never hidden.
- **Given** the shared question package, **when** its tests run, **then** they assert on its own drawing the confirm, the typed and hidden steps, the header, the whole-line forms and the ASCII forms, beside the rules the experiment command's tests already hold it to.

## Decomposition

Hand-run four-piece table (DECOMPOSITION), 2026-12-14, corrected 2026-12-16. The routing awaits a person's confirmation.

| Piece | Record home | Verdict |
|---|---|---|
| Capability: every interactive command converted to the one look, and the parts of the shared package that needs | this intent | FILE-AS-IS |
| Trust rule: a yes at a terminal is only a key pressed after its question was drawn, never one typed early, swept in with a paste or remembered, and no terminal means no | an ADR and a brief invariant, owed at planning | SPLIT |
| Stance: a person learns abcd's keys once | the question-layout intents already hold it (itd-2610030810350727, itd-2610030810370060) | no new record |
| Plumbing: the palette roles and the key decoder | the CLI surface brief chapter, when the build lands | owed with the build |

Related: itd-2610030810370060 (interviews in a plain terminal with the same layout), iss-2612130557377137 (the question screen wraps prose one column too wide).

## Open Questions

- What does ESC do at a question that follows work already done? "Back, with nothing done" cannot hold there. The sites are the plugin-levelling confirm after `abcd update` has replaced the binary, the adopt confirms of `abcd history ingest`, which follow a first ingest, the setups that act on each answer as it is given (`ahoy install`, `ahoy remote apply`, `site setup`), and the written interviews, where an agent has already acted on the earlier answers. One way is that ESC leaves the question unanswered and the screen says what stays done. `session blueprint`, which goes on today without an answer, needs the same ruling.
- Should a question be drawn wherever the keyboard and the stream it is drawn on are terminals, even with standard output sent elsewhere, and should setup's line-by-line prompter (the plan question, the typed settings, the `[y/N]` confirms) be converted with it? Both need adr-49 amended, and spc-2610030911534855 decided to keep its letter. Rule 2 holds whichever way this is ruled.
- Planning owes two things on rule 2: the questions it makes a confirm, by name, and how they sit with the option lists of itd-2610030810370060.
- Does the product thinker want the look carried over as rules 1, 5, 8, 9, 10 and 11 have it? These are what a person sees.
- Does the technical facilitator confirm rules 2, 3, 4, 6 and 7? These decide what can count as a yes and what may reach the screen. Rule 2 at the drive's typed start changes a documented behaviour: an answer typed ahead of the plan is kept there today.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
