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
---

# Every interactive abcd screen in a terminal shares one look

## Press Release

> **Every question abcd asks at a terminal now looks and answers the same way.** Whether a person is connecting a model service, installing abcd in a repository, starting a drain, updating abcd or setting up an experiment, the screen opens with where they are, marks the row they are on with a yellow `›` instead of an inverted bar, and ends with one line that names the keys that work there, always starting with `ESC back`. ESC is the only way back, and going back keeps every answer already given. A wrong submit says what was wrong in one red line and leaves the screen as it was. Keys that do nothing are ignored, not echoed. When abcd finishes, the terminal is handed back cleanly, so every line it prints starts at the left edge.

> Iris, a product thinker (they/them), learned the keys once, setting up an experiment, and found the same keys and the same look when they connected a model service the next day.

> Nia, a technical facilitator (they/them), reads the last screen of an install in their scrollback and every line lines up at the left edge, with no line pushed across by where the cursor was left.

## Why This Matters

The product thinker approved one look for interactive screens on 14 Dec 2026, while judging the mock of the experiment command (itd-2612141509467149). Today each interactive command draws its questions its own way: the shared multi-select marks its cursor with an inverted bar, some lists offer a Back row while others take ESC, the key lines differ in wording and order or are missing, several confirms are a bare `[y/N]` read a line at a time, and a final screen drawn before the terminal leaves raw mode can start its lines part-way across. A person who learns one screen does not know the next, and a screen whose lines are not at the left edge reads as broken. Writing the rules into the experiment command alone would add one more private look; putting them in the shared question package gives every command the same look and makes the next command get it for free.

## Mechanism

We expect one look across every interactive command because the rules move into the shared question package, `internal/surface/cli/ask`, which every interactive command already imports or can import, and a command that draws through it cannot draw differently. The rules the package takes on:

- **Selector.** The row under the cursor is marked by a yellow `›` before it, on every kind of list (pick-one, tick and radio). That row's label is yellow too; its grey note stays grey. No inverted or highlighted bar, and no visible terminal cursor while a screen is up (hidden on start, shown again on every way out).
- **ESC is the only back.** No list carries a Back row. ESC on the first step ends the command with nothing done, exit 0.
- **One key line per screen**, in the agreed wording, always starting with `ESC back`:
  - a pick-one list: `ESC back   ↑↓ choose   ENTER select`
  - a tick list: `ESC back   ↑↓ choose   SPACE select   ENTER done`
  - a confirm: `ESC back   y <verb>` (for example `y start`), where only `y` or `Y` acts
  - extra keys a screen takes are named on its line in the same form (for example `d details`, `←→ level`).
- **Tick lists.** SPACE ticks or unticks and ENTER is done; a radio list (exactly one) moves its single `●` with SPACE.
- **A wrong submit** (ENTER with nothing ticked, or fewer than the minimum) redraws the same screen with one red `✗ <rule>` line above the question.
- **Remembered answers.** Going back keeps every earlier answer: the cursor starts on the remembered row and the ticks stay.
- **Header.** A multi-step screen opens with the command and version, then the steps on the chosen path as a tree (`├─`/`└─`), grey, with only the current step's value blue, answered steps showing their value and later steps `·`.
- **Left edge.** The terminal is restored from raw mode before any final output is written, so every line of the end screen, a summary or an error starts at column 0.
- **Invalid keys are ignored.** A key that does not act on the current screen does nothing and echoes nothing.
- **Colours** come from named roles in `internal/term`'s palette (a selector role and a current-value role are added beside the existing hint, positive, warning and danger roles), so `NO_COLOR` and the plain look keep every mark and word with no colour code, and the ASCII look keeps `>` for `›`.

The package offers these as the only way to draw a list, a confirm and a step header, and each command below is converted to draw through it. The reference for the look is the approved experiment mock, whose source and spec are kept in the main checkout's local scratch (`.abcd/.work.local/scratch/handover-1213/mock/`) for the builder; the experiment intent's "What It Looks Like" section is the written form.

### Commands to convert

Found by every caller of the shared question package and every place a command reads a key or a line from a terminal, on 14 Dec 2026:

- **`abcd ahoy connect`** — the connect wizard, flow and guide (draws through the package, with its own tree and `readKey`).
- **`abcd ahoy install`** — the drawn setup questions and the `[y/N]` confirms of its line-by-line prompter, including the tool-install confirm.
- **`abcd ahoy remote apply`**, **`abcd site setup`**, and **`abcd session setup`**, **`session blueprint`** and **`session page`** — the same setup prompter as install (its drawn questions and its `[y/N]` fallback).
- **`abcd ahoy credential`** — the key read for a credential home.
- **`abcd drain --drive`** — the start question (its key-mode ask and its line-read fallback) and the board's key handling.
- **`abcd update`** — the `[y/N]` update confirm, and the plugin-levelling confirm.
- **`abcd needs add`** — the `[y/N]` register confirm.
- **`abcd history ingest`** — the `[y/N]` adopt confirm per project.
- **`abcd library add`** — the source class question.
- **`abcd intent interview`** and **`abcd reflect interview`** — the written interview's drawn questions.
- **`abcd decide --reviewed`** — the typed decision id read at the terminal.
- **`abcd experiment`** — built to this look from the start (itd-2612141509467149).

`abcd start` asks nothing of its own (it checks for a terminal, then hands the terminal to the host session), so only the left-edge rule applies to the lines it prints before the hand-over.

## Scope Conditions

- Interactive screens only: a command whose input or output is not a terminal keeps its plain or `--json` output and its refusals unchanged.
- The numbered fallback the package serves under `TERM=dumb`, `ABCD_ACCESSIBLE` or `ACCESSIBLE`, and `interview.list` set to numbered, stays as it is, including its "Type a number…" hint: it is the mode a screen reader is served by, and it never enters raw mode. The rules above bind the arrow-key mode.
- Questions abcd's agents put inside a host session are drawn by the host and are out of scope; only abcd's own terminal screens change.
- The drive's board, its full view and its look key (itd-2611150636498012, itd-2612111629101711) keep their own layout; only their key lines and selector follow these rules.

## Acceptance Criteria

- **Given** any command in the list above at a terminal, **when** a person moves through one of its lists, **then** the cursor's row is marked by a yellow `›` with a yellow label and a grey note, no row is drawn inverted or highlighted, no terminal cursor is visible, and no list has a Back row.
- **Given** any interactive screen of those commands, **when** it is drawn, **then** it ends with exactly one key line that starts with `ESC back` and uses the agreed wording for its kind of list, and no other footer.
- **Given** a tick list with a minimum, **when** the person presses ENTER with too few ticked, **then** the same screen is redrawn with one red `✗ <rule>` line above the question and nothing is submitted.
- **Given** a person on a later step, **when** they press ESC and then return, **then** each earlier answer is kept, with the cursor on the remembered row and the ticks in place; and **given** the first step, **when** they press ESC, **then** the command ends with nothing done and exit 0.
- **Given** any screen, **when** the person presses a key that the screen's key line does not name, **then** nothing changes and nothing is echoed.
- **Given** a command that ends after an interactive screen, normally, on a refusal, or on Ctrl-C (exit 130), **when** it writes its final lines, **then** the terminal is out of raw mode first and every line starts at column 0.
- **Given** `NO_COLOR`, the plain look or the ASCII look, **when** any of those screens is drawn, **then** no colour code is written and every mark and word is still present (`>` for `›` in ASCII).
- **Given** the numbered fallback, **when** a question is put, **then** it is drawn and read as before.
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
