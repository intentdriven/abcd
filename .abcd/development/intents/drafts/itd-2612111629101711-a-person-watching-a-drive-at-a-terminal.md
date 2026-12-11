---
id: itd-2612111629101711
slug: a-person-watching-a-drive-at-a-terminal
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
related_intents: [itd-2611150636498012]
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# The board of runs gets a full view, search and terminal features

## Press Release

> A person watching a drive at a terminal opens a full view of its runs on top of the board when the board alone is not enough. On a wide window the list of runs and the selected run's detail stand side by side, and on a narrow one they show one at a time. The person searches and filters a run's history by the text shown, copies a run's whole id or a command the drive composed, and opens a window that lists every key the view takes. At its start the drive asks the terminal what it can do and uses only what was answered: a notification when a run needs the person, progress in the tab, the drive's state in the window's title, and pull requests as links. A key moves the look between standard, high contrast and plain while the drive runs. None of it is required: the board stays the live screen, and a terminal that answers nothing gets the board as it is today.

## Why This Matters

The board of runs (dcn-2612080855587672) is the drive's live screen: it shows the runs in hand and those that ended in the last hour, opens one run's detail and lists what is the person's. It shows a run's state, not its history, so a person who wants to know why a run took three rounds, or to find the run that touched one file, leaves the drive for the run's log. The keys and full screen intent, itd-2611150636498012, asked for that view, for the terminal's own features and for a key to change the look; they were built in pull request 2043 and deleted in a later commit of the same pull request, when the board replaced the views they belonged to, so they existed only in that pull request's branch commits and never reached a merge result on the default branch (dcn-2612111606591165). This draft asks for them again on top of the board, each to be weighed against the board as it now stands, and none to be built because it once was.

## Mechanism

We expect a person to leave the drive's terminal for a run's log less often once the history is a key away, because the board already holds every run's events in its model and only lacks a view that shows them whole.

## Scope Conditions

- The board of runs (dcn-2612080855587672), its key line, its yours view and the state's words stay those of itd-2611150636498012, itd-2611141610192096 and itd-2611141610197753. This draft adds the full view, its panes, the `?` window, search, filter and copy, the look key and the terminal's features on top of them.
- The full view needs a window of 40 columns and 10 rows; two panes need 90 columns. Ghostty is the first target, and iTerm2 and Terminal.app are checked.
- A terminal feature beyond the redraw (frames written as one, a keyboard protocol, focus, links, a progress report, a notification, the window's title, a copy to the clipboard) is used only where the terminal answered: a feature with a question of its own waits for that answer, the link, the progress report and the window's title wait for an answer to any question, and the copy waits for the answer to the keyboard question. The drive works without each.
- A drive started from a plain terminal that draws the board and reads keys; a pipe, a dumb terminal and a headless drive are out of it.
- Terminals that answer a feature question within a fifth of a second; one that answers late is treated as one that does not answer.

## Acceptance Criteria

- **Given** a drive drawing the board in a window of 40 columns and 10 rows or more, **when** a person opens the full view, **then** it lists every run of the drive, grouped as the board groups them, each group with its count and what is new since the person last looked; Enter goes into a run's history, then a stage's rounds and findings, then one finding whole; Esc goes back one level and at the top returns to the board; no key of the view but the stop keys acts on the drive, and the drive runs on while it is open; text the drive did not write is made safe before it is drawn in the view or a window.
- **Given** the full view, **when** a person searches or filters, **then** the match is on the text shown, Esc restores what was there, and no id typed in is ever resolved to a record; **when** they copy, **then** only a whole id or a command the drive composed is copied, where the terminal allows it, and the key line says what was copied.
- **Given** the full view in a window of 90 columns or more, **then** the list and the selected run's detail stand side by side; **given** fewer, **then** one shows at a time; **given** fewer than 40 columns or 10 rows, **then** the board's lines and one line saying the window is too small. **When** the window changes size, **then** the selection, the level and the scroll position are kept.
- **Given** the board or the full view, **when** a person presses `?`, **then** a window lists every key the view takes, and closing it returns to the view as it was.
- **Given** a terminal feature beyond the redraw (a notification, progress in the tab, the window's title, links), **when** the drive starts, **then** it asks the terminal, waits a fifth of a second at most and uses only what was answered; everything it switched on is switched off on every way out, a suspend and a crash included; and with nothing answered the board is drawn as it is without this intent. Text the drive did not write is made safe before it reaches a title, a notification or a link, and a link carries only a pull request's number on the forge the checkout's remote names.
- **Given** a drive drawing the board, **when** a person presses the look key, **then** the look moves through standard, high contrast and plain, the key line names the look for two seconds, and a change to plain leaves the board for plain lines with no escape byte after it. **Given** `NO_COLOR`, **then** no colour code is written in any look.

## Open Questions

1. Which of these are still wanted now that the board is the live screen? Each criterion above can be planned or dropped on its own.
2. The look key would undo part of dcn-2612080930210919, which picks the look at the start with no key to switch it; planning it needs a decision that drops that part.

## Typed Links

- related: itd-2611150636498012 (the drive's keys and full screen). Its criteria 7, 8, 9 and 12, the look key of its criterion 10, the `?` window of its criterion 1 and the copy key of its criterion 6 moved here on 2026-12-11 (dcn-2612111606591165). The first three scope conditions above carry the parts of its conditions cond-2611251808088680, cond-2612021752259387 and cond-2612021752252460 that spoke of these views and features; they are unmarked here until this draft's planning stamps them.
- related: dcn-2612080855587672 (the board of runs replaces the list and quick views). The full view asked for here is built on top of the board and does not replace it.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
