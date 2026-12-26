---
id: itd-2612241549300419
slug: one-screen-in-the-terminal-shows-which
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
blocked_by: [itd-2612100728152309]
builds_on: [itd-2612100728152309, itd-2612092118041024, itd-2612241549284040]
refines: [itd-2612161516090811]
related_intents: [itd-2612161516090811, itd-2612141858405723, itd-2612161234177016, itd-2611150636483483, itd-2612230820598786, itd-2612232132490271]
related_adrs: [adr-2612100728170293, adr-2612100728177286]
related_issues: [iss-2612241550446637]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
held: "Waits for the table of itd-2612100728152309, which it draws, and for the spending ledger of itd-2612232132490271 and the Codex reviewer on the default branch; its writing steps also for a key for one exact model for an agent and one for a class's fallback, which no intent has yet; any step that sets or takes a class's fallback waits as well, until the person accepts dcn-2612241550434830"
---

# One terminal screen shows and sets which model each agent runs on

## Press Release

> **One screen in the terminal shows which model each of abcd's agents runs on, and changes it.** A person types `abcd ahoy agents`. Status greets them first: is there a working model behind every agent, and how much has been configured, with each number leading to its list. The agents view puts the agents under the names of their categories (builders, reviewers, judges, planners, researchers, writers), for one kind of run at a time: a drain, a build or a session. Each agent shows its class, its model and its effort. They set a whole category at once or one agent alone, and a second view sets what each class means. Every agent has a page that says what it does, which tools it may use, how large its prompt is and how its runs went. Nothing is saved until they say yes.

> Nia, a technical facilitator (they/them), wants their unattended reviews on a stronger model than the builds. They open the screen, choose the reviewers in a drain, pick a class, see that one reviewer has a setting of its own, and keep it.

## Why This Matters

abcd ships its agents as prompts and starts a few more roles of its own, and no view shows what each of them runs on. The class map, the reviewers' classes, the time limits and the runners are separate keys in a settings file, each explained in a different chapter. itd-2612100728152309 gives every role a class in every kind of run and a command that prints the table. This intent gives that table a screen, so that a person can read it by category and change it without knowing the keys.

The person tried a working mock of this screen on 24 December 2026 (lab `lab-261224113850-f91144f`) and corrected it over several rounds: the categories, the questions and the pages. Their approval of it, to be built unchanged, followed on 25 December (dcn-2612251929092081).

## Mechanism

We expect a person to say which model an agent runs on, and to change it, without help, because the screen groups the agents under six names, shows the model beside the class, and asks before a change reaches an agent they did not name. This would be shown wrong if a person changes a category and is surprised by what one of its agents runs on afterwards, or if the screen and the table of itd-2612100728152309 ever give two answers.

## Scope Conditions

- At a terminal, on macOS and Linux. In a host session, or where the output is not a terminal, the same facts come as plain text or JSON and nothing can be changed. As for the drawn screen, it appears exactly when that of itd-2612241549284040 would: a process marked by an agent host or by a run stage is refused it and receives redacted text.
- A manual model is one exact model chosen for a category or an agent in place of a class. On the screen it is called the person's pick.
- The agents abcd ships and the roles it starts itself. An agent a repository or a person adds is listed only once abcd starts it.
- In a session the host starts the agents. There the class is what abcd asks for, and the screen says asked, not confirmed, as itd-2612100728152309 has it.
- The settings are those of itd-2612100728152309 and itd-2612092118041024, but for two that neither has: one exact model for an agent with the effort it runs at, both in one key, which goes into the first, and a class's fallback, whose key goes into the second. Each gets it by an amendment before the step that writes it is planned (dcn-2612241550434830). An effort set by itself, for an agent that still takes its class's model, goes into that same key for the agent, so one amendment covers both (dcn-2612251929092081). The effort of a review on its own is the setting of itd-2612230820598786, another draft. No step of this screen is built before the first can say what every role runs on in every kind of run, since today only the two code reviewers and the judge have a class.

## Acceptance Criteria

The first step, which reads and changes no setting:

- **Given** the drawn screen, **when** it opens, **then** status is its landing view, telling if any agent lacks a working model and tallying the configuration, and picking a tally opens the matching list.
- **Given** any view, **when** it is drawn, resized or used, **then** it behaves and looks as the services screen of itd-2612241549284040 does, keyboard, mouse, window handling and status included.
- **Given** a model that its server no longer has, **when** a view shows it, **then** it does not appear usable.
- **Given** any settings, **when** a person types `abcd ahoy agents` at a terminal, **then** the agents view lists, for a single kind of run, its agents beneath their category headings, each with its class, model and effort, and the answer for each is the one the table of itd-2612100728152309 gives; once steps 1 and 2 of itd-2612230820598786 have landed, a review whose effort is set apart from its class shows that effort, and a model that takes no effort shows none; until then each shows the effort of its class.
- **Given** the three kinds of run, **when** the person moves from one to another, **then** their names keep their places and one line says what the chosen kind of run is.
- **Given** more agents than the window can hold, **when** the screen is drawn, **then** the categories are folded and say how many agents each holds, and one key opens a category; **given** they fit, **then** every agent is shown and nothing folds.
- **Given** an agent's page, **when** it is opened, **then** it shows what the agent does, what starts it, where it is used, how many tools it may use and which in that kind of run, the size of its prompt in words, its version, and, from abcd's own record of its launches and for as long as that record goes back, how many runs there were, how long they took, how many tokens they used and how many failed.
- **Given** runs that a host session started, **when** the page counts them, **then** it says that abcd does not measure them rather than leaving them out.
- **Given** one of the two code reviewers that would run on the same model as the builder it reviews, **when** that kind of run is shown, **then** the screen says so and names the reviewer, by the same test as the reviewer floor of itd-2612092118041024; where the builder's model is the host session's and so unknown, it says that it cannot tell.
- **Given** a host session, **when** `/abcd:ahoy` is asked about agents, **then** the page relays the same facts from the JSON form and names the command to type in a terminal; it changes nothing.
- **Given** output of `abcd ahoy agents` of whatever sort, **when** it mentions a service, an account or a second repository, **then** it redacts exactly as itd-2612241549284040 prescribes for that sort, never revealing a fragment of a key or the owner of a sign-in.

The later steps, which write:

- **Given** an agent's session, or a process a run of abcd started, **when** it tries to save from the screen, **then** the checks that guard the person's review mark (`abcd decide --reviewed`) refuse it, nothing is written, and the refusal says that the person does this, whatever the technical facilitator's mode; like those checks it stops a mistake and is no wall (adr-42). It cannot shut out every program running as the person, and the screen says that where it saves.
- **Given** a category, **when** the person picks another class or model for it, **then** abcd first shows, agent by agent, the present choice beside the one the change would give, and asks; an agent with a setting of its own keeps it unless the person chooses to replace it, and going back changes nothing.
- **Given** one agent, **when** the person gives it a class or a model of its own, **then** its row is marked as differing from its category, and one choice makes it follow the category again.
- **Given** an agent that takes its class's model, **when** the person sets an effort for that agent alone, **then** it goes on following that model.
- **Given** an open class choice, **when** the highlighted option or the effort changes, **then** a preview line updates with the resulting model and effort.
- **Given** a manual model, **when** it is picked, **then** the list shows models from connected services only, says what stands in the way of each that cannot be used, a service that is off among them, offers for picking no model that its server no longer has, and asks for the effort next, unless the server sets its own or the model takes none.
- **Given** at least one manual model, **when** the screen opens, **then** the status view says how many agents use one, and so does the first row of the agents view, and either count opens the list of them.
- **Given** the second view, **when** the person changes a class's model or effort, **then** every agent of that class follows, but for an agent with a manual model; a review whose own effort the person set keeps it, and where only abcd's own higher effort for a review stands against the class's, the order of itd-2612230820598786 decides.
- **Given** a class on a subscription, **when** the person opens it, **then** they can name a connected key that is on, and a model, as its fallback, and take it away again; there is none until they do, the screen says that it spends money within that key's limit, a running drive holds it as it holds the other settings about money, and whether work moves there without asking is something only `abcd ahoy services` turns on.
- **Given** a role that a runner can start, the drain's judge apart, whose time abcd bounds itself, **when** the person opens its page, **then** they can set how long one run may take, between five minutes and twelve hours; **given** a code reviewer, **then** they can also have a second review of each change by another class.
- **Given** a setting that a repository's file sets as well, **when** its row is shown, **then** it names that file, and before a save the screen says that the change does not apply in that repository.
- **Given** an agent's tools, **when** its page shows them, **then** the page offers no way to change them.
- **Given** any change, **when** it is made, **then** the screen says what it was before and that it is not saved; leaving asks first, and leaving with changes says that they will be lost; saving shows every change in one list, names each running drive the save would end before its next stage and says of a class or a review setting that it applies from the next run, and waits for the person's yes; it goes one step up, writes only `~/.abcd.noindex/config.json`, keeps the file as it was beside it, and refuses to write over a file that changed since the screen read it.

## Decomposition

See the table in itd-2612241549284040, which covers both screens. Verdict: SPLIT. Typed links: builds on itd-2612100728152309, whose table and keys this screen draws; builds on itd-2612092118041024 for the vendor row that fills the classes; refines itd-2612161516090811, whose criteria for a person's own class map on the command line this screen meets: they move here when this intent is planned, and that one keeps the discovery of what a machine can reach; related to itd-2612230820598786, whose effort for a review this screen shows. The planned `abcd ahoy models` of itd-2612092118041024 stays the plain listing of the class map; this screen's second view draws the same answer.

## Decisions

- The categories and their agents: builders, the implementer; reviewers, `ruthless-reviewer`, `security-reviewer`, `intent-auditor`, `docs-currency-reviewer` and `lifeboat-reviewer`; judges, the review judge and the drain judge; planners, `planning-interviewer` and `question-drafter`; researchers, `sota-researcher` and the four cold readers; writers, `release-changelog-composer`, `reflection-composer`, `press-release-composer`, `principle-distiller`, `graveyard-interpreter` and `scribe`. The brief groups the same agents by the work they came from; the screen groups them by what they do, and the brief's list says so when this lands.
- A class's fallback here is a model on a key, taken when a subscription is used up. The draft itd-2611150636483483 is about another one, the next smaller class, and is not changed by this.
- The table of itd-2612100728152309 stays the only answer to what an agent runs on. The screen has to tell a category's choice from an agent's own, so that an agent can follow its category again; how that is stored, and how an agent that a later release adds to a category is read, is the spec's to settle within that intent's keys.
- Tools are shown and never set here, since what an agent may do is part of abcd's guard and not a matter of which model it runs on.
- The first real version holds this screen and that of itd-2612241549284040, both able to write (dcn-2612241550434830); the steps that only read land before it.
- The person gave the command its name, `abcd ahoy agents`, on 25 December (dcn-2612251929092081). `abcd agents` already lists the agents a session started.
- Its look is that of a settings screen, approved by the person and shared with itd-2612241549284040. itd-2612141858405723 is about question screens alone (dcn-2612251929092081).
- The kinds of run are the contexts of itd-2612100728152309, named on the screen by the words a person types.

## What's Out of Scope

- The keys themselves, the two that are missing included, and how a role resolves to a model: itd-2612100728152309 and itd-2612092118041024.
- Connecting a service, limits and subscriptions: itd-2612241549284040.
- Choosing a model for the person, or ranking models.
- Editing an agent's prompt or its tools.

## Open Questions

_All resolved on 2026-12-24, by dcn-2612241550434830. How the fallback is shaped is only proposed in dcn-2612241550434830, until the person rules on it._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: with this screen a person finds out which model an agent runs on and changes it, asking nobody. It is wrong if a change to a category leaves them surprised.
