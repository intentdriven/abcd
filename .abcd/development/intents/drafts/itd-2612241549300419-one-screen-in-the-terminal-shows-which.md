---
id: itd-2612241549300419
slug: one-screen-in-the-terminal-shows-which
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2612100728152309, itd-2612092118041024, itd-2612241549284040]
related_intents: [itd-2612161516090811, itd-2612141858405723, itd-2612161234177016, itd-2611150636483483]
related_adrs: [adr-2612100728170293, adr-2612100728177286]
related_issues: [iss-2612241550446637]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# One terminal screen shows and sets which model each agent runs on

## Press Release

> **One screen in the terminal shows which model each of abcd's agents runs on, and changes it.** A person types `abcd ahoy agents` and sees the agents under the names of their categories (builders, reviewers, judges, planners, researchers, writers), for one kind of run at a time: a drain, a build or a session. Each agent shows its class, its model and its effort. They set a whole category at once or one agent alone, and a second view sets what each class means. Every agent has a page that says what it does, which tools it may use, how large its prompt is and how its runs went. Nothing is saved until they say yes.

> Nia, a technical facilitator (they/them), wants their unattended reviews on a stronger model than the builds. They open the screen, choose the reviewers in a drain, pick a class, see that one reviewer has a setting of its own, and keep it.

## Why This Matters

abcd ships eighteen agents and starts three more roles of its own, and no view shows what any of them runs on. The class map, the reviewers' classes, the time limits and the runners are separate keys in a settings file, each explained in a different chapter. itd-2612100728152309 gives every role a class in every kind of run and a command that prints the table. This intent gives that table a screen, so that a person can read it by category and change it without knowing the keys.

The person tried a working mock of this screen on 24 December 2026 (lab `lab-261224113850-f91144f`) and corrected it until the categories, the questions and the pages said what they needed.

## Mechanism

We expect a person to say which model an agent runs on, and to change it, without help, because the screen groups twenty-one agents under six names, shows the model beside the class, and asks before a change reaches an agent they did not name. This would be shown wrong if a person changes a category and is surprised by what one of its agents runs on afterwards, or if the screen and the table of itd-2612100728152309 ever give two answers.

## Scope Conditions

- At a terminal, on macOS and Linux. In a host session, or where the output is not a terminal, the same facts come as plain text or JSON and nothing can be changed.
- The agents abcd ships and the roles it starts itself. An agent a repository or a person adds is listed only once abcd starts it.
- In a session the host starts the agents. There the class is what abcd asks for, and the screen says asked, not confirmed, as itd-2612100728152309 has it.
- The settings are those of itd-2612100728152309 and itd-2612092118041024. Until the first has landed the step that gives a role its class, the screen reads and does not write.

## Acceptance Criteria

The first step, which only reads:

- **Given** any settings, **when** a person types `abcd ahoy agents` at a terminal, **then** they see the agents of one kind of run under their category names, each with its class, model and effort, and the answer for each is the one the table of itd-2612100728152309 gives.
- **Given** the three kinds of run, **when** the person moves from one to another, **then** their names keep their places and one line says what the chosen kind of run is.
- **Given** more agents than the window can hold, **when** the screen is drawn, **then** the categories are folded and say how many agents each holds, and one key opens a category; **given** they fit, **then** every agent is shown and nothing folds.
- **Given** an agent's page, **when** it is opened, **then** it shows what the agent does, what starts it, where it is used, how many tools it may use and which, the size of its prompt in words, its version, and, from the runs abcd measured, how many there were, how long they took, how many tokens they used and how many failed.
- **Given** runs that a host session started, **when** the page counts them, **then** it says that abcd does not measure them rather than leaving them out.
- **Given** a reviewer that would run on the same model as the builder it reviews, **when** that kind of run is shown, **then** the screen says so and names the reviewer.
- **Given** a host session, **when** `/abcd:ahoy` is asked about agents, **then** the page relays the same facts from the JSON form and names the command to type in a terminal; it changes nothing.

The later steps, which write:

- **Given** a category, **when** the person picks another class or model for it, **then** abcd first shows what each of its agents runs on now and asks; an agent with a setting of its own keeps it unless the person chooses to replace it, and going back changes nothing.
- **Given** one agent, **when** the person gives it a class or a model of its own, **then** its row is marked as differing from its category, and one choice makes it follow the category again.
- **Given** a manual model, **when** it is picked, **then** the list shows models from connected services only, says what stands in the way of each that cannot be used, and asks for the effort next, unless the server sets its own.
- **Given** at least one manual model, **when** the first view opens, **then** its first row counts the agents that use one and opens a list of them.
- **Given** the second view, **when** the person changes a class's model, effort or fallback, **then** every agent of that class follows, and an agent with a manual model does not.
- **Given** an agent abcd starts itself, **when** the person opens its page, **then** they can set how long one run may take, between five minutes and twelve hours; **given** a code reviewer, **then** they can also have a second review of each change by another class.
- **Given** an agent's tools, **when** its page shows them, **then** nothing there widens them.
- **Given** any change, **when** it is made, **then** the screen says what it was before and that it is not saved; saving is the person's yes, writes only `~/.abcd.noindex/config.json`, keeps the file as it was beside it, and refuses to write over a file that changed since the screen read it.

## Decomposition

See the table in itd-2612241549284040, which covers both screens. Verdict: SPLIT. Typed links: builds on itd-2612100728152309, whose table and keys this screen draws; builds on itd-2612092118041024 for the vendor row that fills the classes; refines itd-2612161516090811, whose criteria for a person's own class map on the command line this screen would meet. Which of the two keeps those criteria is settled when either is planned.

## Decisions

- The categories are a way of reading and setting, not a new layer: a category's choice is stored for each of its roles, so the table of itd-2612100728152309 stays the only answer. The spec settles how a category that a later release adds an agent to is read.
- Tools are shown and never set here, since what an agent may do is a safety rule (adr-2612100728177286).
- The command's name, `abcd ahoy agents`, is a working name (dcn-2612241550434830). `abcd agents` already lists the agents a session started.
- The kinds of run are the contexts of itd-2612100728152309, named on the screen by the words a person types.

## What's Out of Scope

- The keys themselves and how a role resolves to a model: itd-2612100728152309 and itd-2612092118041024.
- Connecting a service, limits and subscriptions: itd-2612241549284040.
- Choosing a model for the person, or ranking models.
- Editing an agent's prompt or its tools.

## Open Questions

_All resolved on 2026-12-24, by dcn-2612241550434830._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
