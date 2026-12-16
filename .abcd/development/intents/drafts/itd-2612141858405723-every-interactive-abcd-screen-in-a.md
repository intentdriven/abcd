---
id: itd-2612141858405723
slug: every-interactive-abcd-screen-in-a
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
origin: researcher-authored
production_mode: hand-written
related_intents: [itd-2612141509467149]
---

# Every interactive abcd screen in a terminal shares one look

## Press Release

> **Every question abcd asks at a terminal now looks and answers the same way.** Whether a person is connecting a model service, installing abcd in a repository, starting a drain, updating abcd or setting up an experiment, the screen opens with where they are, marks the row they are on with a yellow `›` instead of an inverted bar, and ends with one line that names the keys that work there, always starting with `ESC back`. ESC is the only way back, and going back keeps every answer already given. A wrong submit says what was wrong in one red line and leaves the screen as it was. Keys that do nothing are ignored, not echoed. When abcd finishes, the terminal is handed back cleanly, so every line it prints starts at the left edge.

> Iris, a product thinker (they/them), learned the keys once, setting up an experiment, and found the same keys and the same look when they connected a model service the next day.

> Nia, a technical facilitator (they/them), reads the last screen of an install in their scrollback and every line lines up at the left edge, with no line pushed across by where the cursor was left.

## Why This Matters

On 14 Dec 2026 the product thinker approved the mock of the experiment command (itd-2612141509467149), and then asked for abcd's other interactive screens to follow the same look. Today each interactive command draws its questions its own way: the shared multi-select marks its cursor with an inverted bar, some lists offer a Back row while others take ESC, the key lines differ in wording and order or are missing, several confirms are a bare `[y/N]` read a line at a time, and a final screen drawn before the terminal leaves raw mode can start its lines part-way across. A person who learns one screen does not know the next, and a screen whose lines are not at the left edge reads as broken. Writing the rules into the experiment command alone would add one more private look; putting them in the shared question package gives every command the same look and makes the next command get it for free.

## Mechanism

We expect one look across every interactive command because the rules move into the shared question package, `internal/surface/cli/ask`, which every interactive command already imports or can import, and a command that draws through it cannot draw differently. The rules the package takes on:

- **Selector.** The row under the cursor is marked by a yellow `›` before it, on every kind of list (pick-one, tick and radio). That row's label is yellow too; its grey note stays grey. No inverted or highlighted bar, and no visible terminal cursor while a screen is up (hidden on start, shown again on every way out), except where the person types (Typed input, below).
- **ESC is the only back.** No list carries a Back row. ESC on the first step ends the command with nothing done and exit 0, except where the command already documents another exit code for a question left unanswered: each verb keeps its documented exit codes (`needs register`, and `needs add` with `--path`, exit 1 when not confirmed; `library add` exits 2 when its class is not chosen).
- **One key line per question screen**, in the agreed wording, always starting with `ESC back`:
  - a pick-one list: `ESC back   ↑↓ choose   ENTER select`
  - a tick list: `ESC back   ↑↓ choose   SPACE select   ENTER done`
  - a confirm: `ESC back   y <verb>` (for example `y start`), where only `y` or `Y` acts
  - extra keys a screen takes are named on its line in the same form (for example `d details`, `←→ level`).
- **Typed input.** A list that narrows as the person types (itd-2610030810370060, criterion B6) keeps doing so, and a step answered by typing stays one. On both, the key line names the typing (`ESC back   type to narrow   ↑↓ choose   ENTER select` for such a list, `ESC back   type to answer   ENTER done` for a typed step), every printable key goes into the text, and the terminal cursor shows where the text goes. In a narrowing list ESC first clears what is typed, as it does today, and goes back when nothing is typed. A pasted key is still never shown.
- **Tick lists.** SPACE ticks or unticks and ENTER is done; a radio list (exactly one) moves its single `●` with SPACE.
- **A wrong submit** (ENTER with nothing ticked, or fewer than the minimum) redraws the same screen with one red `✗ <rule>` line above the question.
- **Remembered answers.** Going back keeps every earlier answer: the cursor starts on the remembered row and the ticks stay.
- **Header.** A multi-step screen opens with the command and version, then the steps on the chosen path as a tree (`├─`/`└─`), grey, with only the current step's value blue, answered steps showing their value and later steps `·`.
- **Left edge.** The terminal is restored from raw mode before any final output is written, so every line of the end screen, a summary or an error starts at column 0.
- **Invalid keys are ignored.** A key that does not act on the current screen does nothing and echoes nothing.
- **Colours** come from named roles in `internal/term`'s palette (a selector role and a current-value role are added beside the existing hint, positive, warning and danger roles), so `NO_COLOR` and the plain look keep every mark and word with no colour code, and the ASCII look writes each mark in the form the shared code already gives it: `>` for `›`, `x` for `✗`, `[x]` and `[ ]` for a list's `●` and `○`, `|-` and `` `- `` for `├─` and `└─`, and `up/down` for `↑↓`. The places that map nothing today (the package's own key line, the connect wizard's `✗` line) take the same forms.

The package offers these as the only way to draw a list, a confirm and a step header, and each command below is converted to draw through it. The rules above restate the approved experiment mock for every command, with two more it fixes: labels are plain and every explanation beside them is grey, and what is chosen decides the list (a setting is a pick-one list, things are a tick list). Its screens are written out in the "What It Looks Like" section of the experiment intent (itd-2612141509467149).

### Commands to convert

Found by every caller of the shared question package and every place a command reads a key or a line from a terminal, on 14 Dec 2026:

- **`abcd ahoy connect`** — the connect wizard and flow: its lists and typed steps (drawn through the package, with its own tree), the hidden key paste, and the one-key `(y/N)` confirm before a saved key is replaced.
- **`abcd ahoy install`** — the drawn setup questions, and its line-by-line prompter: the `[proceed/customise/cancel]` plan question, the typed value of each setting, and the `[y/N]` confirms, including the tool-install confirm.
- **`abcd ahoy remote apply`**, **`abcd site setup`**, and **`abcd session setup`**, **`session blueprint`** and **`session page`** — the same setup prompter as install (its drawn questions and its line-by-line fallback).
- **`abcd drain --drive`** — the start question (its key-mode ask and its line-read fallback), whose key line becomes `ESC back   y start   ? plan`, and the selector on the board's lists. The key lines of the board, its stop questions and its log stay as they are.
- **`abcd update`** — the `[y/N]` update confirm, and the plugin-levelling confirm.
- **`abcd needs register`** — the `[y/N]` register confirm, which `abcd needs add` reaches only with `--path`.
- **`abcd history ingest`** — the `[y/N]` adopt confirm per project.
- **`abcd library add`** — the source class question.
- **`abcd intent interview`** and **`abcd reflect interview`** — the written interview's drawn questions.
- **`abcd decide --reviewed`** — the typed decision id read at the terminal.
- **`abcd experiment`** — built to this look from the start (itd-2612141509467149).

`abcd start` asks nothing of its own (it checks for a terminal, then hands the terminal to the host session), so only the left-edge rule applies to the lines it prints before the hand-over. `abcd ahoy credential` takes its key only from a pipe and refuses a terminal, and `abcd ahoy connect --guide` reads no key, so neither has a screen to convert.

## Scope Conditions

- Interactive screens only: a command whose input or output is not a terminal keeps its plain or `--json` output and its refusals unchanged.
- The numbered fallback the package serves under `TERM=dumb`, `ABCD_ACCESSIBLE` or `ACCESSIBLE`, and `interview.list` set to numbered, stays as it is, including its "Type a number…" hint: it is the mode a screen reader is served by (itd-2610030810370060, decision 3), and it never enters raw mode. Today it covers only the pick-one list: the package's tick list enters raw mode whatever the settings. Converting a command must not take the line-read form away, so under the same settings the package also asks every confirm, tick list and radio list as whole lines. The rules above bind the arrow-key mode.
- Questions abcd's agents put inside a host session are drawn by the host and are out of scope; only abcd's own terminal screens change.
- The drive's board, its full view and its look key (itd-2611150636498012, itd-2612111629101711) keep their own layout and their own key lines, each naming only keys that work in that view: the board at rest has nothing to go back to and shows no ESC, and a stop is still asked about before it is made, with `ESC keep going`. Only the board's selector and the drive's start question follow these rules.

## Acceptance Criteria

- **Given** any command in the list above at a terminal, **when** a person moves through one of its lists, **then** the cursor's row is marked by a yellow `›` with a yellow label and a grey note, no row is drawn inverted or highlighted, no terminal cursor is visible unless the list narrows by typing, and no list has a Back row.
- **Given** any question screen of those commands, **when** it is drawn, **then** it ends with exactly one key line that starts with `ESC back` and uses the agreed wording for its kind of question, and no other footer.
- **Given** a list that narrows or a step answered by typing, **when** the person types printable characters, **then** they narrow the list or appear in the answer (a pasted key alone is not shown), the terminal cursor is visible, and the key line names the typing.
- **Given** a drive at a terminal whose keys it reads, **when** its board, a stop question or its log is drawn, **then** its key line is the one it has today, with no ESC on the board at rest and `ESC keep going` on the question that stops all lanes; and **when** its start question is drawn, **then** the key line reads `ESC back   y start   ? plan`.
- **Given** a tick list with a minimum, **when** the person presses ENTER with too few ticked, **then** the same screen is redrawn with one red `✗ <rule>` line above the question and nothing is submitted.
- **Given** a person on a later step of a question flow, **when** they press ESC and then return, **then** each earlier answer is kept, with the cursor on the remembered row and the ticks in place; and **given** the first step of a question flow, **when** they press ESC with nothing typed, **then** the command ends with nothing done and exit 0, or with the exit code the command already documents for a question left unanswered (1 from `needs register` and `needs add --path`, 2 from `library add`).
- **Given** any question screen, **when** the person presses a key that the screen's key line does not name (typing, where the line names it, covers every printable key), **then** nothing changes and nothing is echoed.
- **Given** a command that ends after an interactive screen, normally, on a refusal, or on Ctrl-C (exit 130), **when** it writes its final lines, **then** the terminal is out of raw mode first and every line starts at column 0.
- **Given** `NO_COLOR`, the plain look or the ASCII look, **when** any of those screens is drawn, **then** no colour code is written and every mark and word is still present, in ASCII as `>` for `›`, `x` for `✗`, `[x]` for `●`, `|-` for `├─` and `up/down` for `↑↓`.
- **Given** the numbered fallback, **when** a pick-one question is put, **then** it is drawn and read as before.
- **Given** `TERM=dumb`, `ABCD_ACCESSIBLE` or `ACCESSIBLE` set, or `interview.list` set to numbered, **when** any command in the list above asks a confirm, a tick list or a radio list, **then** it is asked and answered as whole lines, the terminal never enters raw mode, and the cursor is never hidden.
- **Given** the shared question package, **when** its tests run, **then** they assert each rule above on the package's own drawing (no inverted bar, no Back row, one key line per screen, the colours, the left edge), so a command that draws through it cannot break them.

## Decomposition

Hand-run four-piece table (DECOMPOSITION), 2026-12-14.

| Piece | Record home | Verdict |
|---|---|---|
| Capability: one interactive look in the shared question package, and every interactive command converted to it | this intent | FILE-AS-IS |
| Trust rule: none; the change alters how questions are drawn, not what any command may do or who may answer | no ADR | no new record |
| Stance: a person learns abcd's keys once | the question-layout intents already hold it (itd-2610030810350727, itd-2610030810370060) | no new record |
| Plumbing: the palette roles, raw-mode restore ordering and the key decoder | the CLI surface brief chapter, when the build lands | owed with the build |

Verdict: FILE-AS-IS. Related: itd-2612141509467149 (the experiment command, the first to be built to this look), itd-2610030810370060 (interviews in a plain terminal with the same layout), iss-2612130557377137 (the question screen wraps prose one column too wide).

## Open Questions

_None recorded yet._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
