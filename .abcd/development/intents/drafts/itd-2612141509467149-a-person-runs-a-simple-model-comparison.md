---
id: itd-2612141509467149
slug: a-person-runs-a-simple-model-comparison
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# A person runs a simple model-comparison experiment from one

## Press Release

> A person runs a simple model-comparison experiment from one CLI command. abcd asks which models to use for building and which for reviewing, offering every route it can reach (a local model server, an OpenAI-compatible API, a subscription host) and probing each pick answers; it then plans, takes one approval, launches every copy, records the machine's load throughout (memory, swap, CPU, GPU, the local server's memory, overlapping test runs), and ends with a short summary of findings per model: pass rate, review verdicts, minutes per copy and peak load. No hand scripts, no run id copied between commands, no pinned-binary mismatch. Assumption to test: a small experiment (two tasks, three models, three copies each) takes about 2 to 4 hours unattended on one machine, local models running one at a time, and about 10 minutes of the person's time (choosing models and approving). Grounds: the 14 Dec local-model matrix took three failed tries, two hand-written scripts and a copied run id before it launched (see the handover's WEDNESDAY-MATRIX.md list).

## Why This Matters

> _Why this matters to the user — replace before planning._

## What It Looks Like

The product thinker approved the screens of `abcd experiment` on 14 Dec 2026 after trying an interactive mock. This section is that approved design; the build follows it exactly. The mock's source (`experiment_mock.go`, a reference implementation, not product code) and the mock's own spec (`SPEC.md`) are kept in the main checkout's local scratch, `.abcd/.work.local/scratch/handover-1213/mock/`, for the builder to read; they are not committed.

### Rules for every screen

- **Header.** Each screen opens with `abcd experiment  <version>`, then the steps on the chosen path as a tree (`├─`/`└─`), grey. Only steps on the path taken appear. The current step's value is blue (`…` until answered); answered steps show their value; later steps show `·`.
- **Left edge.** Every line starts at column 0. The terminal is restored from raw mode before the final screen is drawn, so no line of the end screen is indented by a leftover cursor position.
- **No cursor.** The terminal cursor is hidden while the screens run and shown again on every way out.
- **ESC is the only back.** No list has a Back row. Going back keeps every earlier answer: the list cursor starts on the remembered answer and the ticks stay.
- **One key line per screen**, always starting with `ESC back`:
  - a pick-one setting: `ESC back   ↑↓ choose   ENTER select`
  - a tick list (models, work items, sizes): `ESC back   ↑↓ choose   SPACE select   ENTER done`
  - the Earlier list: `ESC back   ↑↓ choose   d details   ENTER select`
  - Thinking: `ESC back   ↑↓ choose   ←→ level   ENTER done`
  - the details screen: `ESC back`
  - Start: `ESC back   y start`
  - No "Type a number…" footer appears anywhere.
- **The row under the cursor** is marked by a yellow `›` before it, on every kind of list. Its label is yellow too; its grey note stays grey. There is no inverted or highlighted bar.
- **Colours.** Labels are plain; every explanation is grey; only the current step's tree value is blue. Pass counts are green when every try passed, orange when some failed, red when none passed. Errors are a red `✗` line.
- **Only valid keys act.** Any other key does nothing and echoes nothing.
- **A wrong submit** (ENTER with nothing ticked, say) redraws the same screen with one red `✗ <rule>` line above the question.
- **Two kinds of list.** A setting (what to build, how to pick, how many, tries, time) is a pick-one list where ENTER selects. Things (sizes, work items, models, metrics) are a tick list where SPACE ticks or unticks and ENTER is done. The reviewer takes exactly one: SPACE moves the single `●`.
- **Estimates** are written `(~30 h)` and `(~$3.60)` everywhere.

### The steps, in order

1. **Build** — What should it build? Issues, Intents or Both (setting).
2. **Pick** — Which issues to build? (the wording follows Build: intents, or issues and intents). Random (grey: you choose the sizes and how many), Repeat (grey: previous experiment with new models), Manual (grey: select the ones to build). The path splits here:
   - **Random:** **Sizes** — which sizes it may pick from (tick list, at least one; Small, Medium, Large, each with a grey meaning and how many are ready), then **How many** — 1, 2, 3 or 5 (setting).
   - **Repeat:** **Earlier** — which experiment to repeat (setting; see below).
   - **Manual:** **Work** — which to build (tick list, at least one; ready items filtered by Build, each labelled `<id>  <short title>` with the size alone in grey).
3. **Reviewer** — Which model reviews every try? ("reviews" in yellow; exactly one; default Opus 5.5).
4. **Builders** — Which model(s) build every try? ("build" in yellow; at least two; each builder is compared with every other, none is the baseline). Each model's label is plain and its grey note is `<route> (<detail>)`, such as `local (20 GB)` or `Vertex (~$0.40 a try)`.
5. **Local** — asked only when two or more local models are ticked: One model at a time (grey: steadiest timings; the slowest), which is the default and the cursor's starting row, or Combine N models (grey: N at once; about the summed memory; untested). Combining stays on offer but is marked untested until a run has tried it (see Evidence). The tree shows `one at a time` or `N at once`, and the time estimate uses it.
6. **Metrics** — asked whenever any local model is ticked: what to record while local models run (tick list, all ticked by default, any number including none): GPU use, GPU memory, model server memory, free memory, swap, CPU load, tokens per second, power draw, each with a grey note on what it shows. The tree shows `all 8`, `5 of 8` or `none`. The run itself samples these every 15 seconds and keeps them with its results; no separate sampler is started by hand.
7. **Thinking** — How much should each model think? Asked after Builders, and after Local and Metrics when those are asked. One row per chosen model, the reviewer first, then each builder. Each row is a pick-one setting: LEFT and RIGHT cycle its level, shown as `‹ high ›` in yellow on the cursor's row. Only the levels the model supports are offered (for example off, low, medium, high and max for a cloud model that takes a thinking effort; on and off for a local model with a thinking switch). A model with no thinking control shows a grey `not available` and ↑↓ skips it. The defaults are the levels abcd uses for that model's role today (the reviewer high, builders medium); a Repeat takes the earlier experiment's levels. The tree shows `set per model`.
8. **Tries** — 1 try (grey: quickest), 3 tries (grey: shows whether a result holds up), 5 tries (grey: firmest, and longest).
9. **Time** — how long each try may run: 30 min, 60 min (default), 90 min, 2 h, each with a grey reason. The tree shows e.g. `60 min each`; the plan's hours use it as the upper bound.
10. **Start** — Start the experiment? The plan is a connected grey tree under the question, label then plain value, qualifiers grey: Tries, Time (estimated; a local copy counts as about 1 to 1.5 hours, run one at a time, and the Time step's limit caps each copy), Cost (estimated), Thinking (`reviewer high, builders medium`, or `set per model` when the levels differ), Records (`all metrics`, `5 metrics` or `nothing`, with a grey `(every 15 s)` after the first two), Account (the OS user running it). Only `y` or `Y` starts.

Tree values stay short: `Intents`, `Random`, `Small, Medium`, `3`, `3 picked`, `Opus 5.5`, `3 builders`, `3 each`, `y`.

### The Earlier list and its details screen

- Each row's label is `<date>, <time limit>` (e.g. `14 Dec, 90 min`), with a grey note of the work, models and tries.
- `d` opens a details screen for the row under the cursor, under the same header and tree. It shows a connected tree, labels grey and values plain, columns aligned across rows:
  - Run: the id plain, then the date and time grey.
  - Work: each item's short title plain, then its id grey.
  - Builders, and Reviewer.
  - Tries: `3 tries each` plain, then grey `up to 90 min`.
  - Results: per builder, passed of tried (`6/6`) coloured green, orange or red as above, then grey `(median 18 min)`.
  - Settings: one row per model, its thinking level plain, then the other recorded settings grey, for example `Opus 5.5   thinking high` then grey `temperature 1.0 · seed not available`, or `Ornith-1.0-35B   thinking on` then grey `temperature 0.6 · top-p 0.95 · seed 1214 · 4-bit`.
  - Metrics: what was recorded and its peaks; `not recorded` in grey where it was not.
- ESC on the details screen goes back to the list with the cursor on that row.

### Recorded model settings

Every try records the settings it ran with, wherever the route reports or accepts them: thinking level, temperature, top-p, top-k, seed, maximum output tokens and context length; for a local model, its quantisation and the model server and its version; for a cloud model, the model version or snapshot id. A setting the route does not expose is recorded as not available, never guessed or filled with a default. Which of these each route (the local model server, an OpenAI-compatible API, the subscription host, Vertex) actually exposes is not assumed here: the build checks each against that route's primary documentation and records what it found.

### The Repeat path

- The chosen experiment supplies the work, which is fixed and not asked again.
- The reviewer is kept, not asked: the Reviewer step is skipped and its tree row shows the earlier reviewer with a grey `(as before)`, so results stay comparable.
- The Reviewer step is asked only when the earlier reviewer is no longer available. It then shows a red `✗ <model> is no longer available` line above the question, and nothing is preselected.
- Builders, Thinking, Tries and Time are still shown, filled in from the earlier run (tree values, cursor and ticks), so ENTER through them repeats it exactly and any one can be changed. No grey line names where a prefilled answer came from.

### Endings

- **Started and finished:** the finished tree, then the summary lines: `✓ Started   <run id>` with a grey line of tries and estimated hours under it; then `✓ Finished  <run id>` (a red `✗ Failed` when any try failed to run) with a grey `took <actual time>` under it; a blank line; then `Run abcd experiment report <run id>`. No "you can close this window" line.
- **ESC on the first step:** `nothing was started`, exit 0.
- **Ctrl-C at any step:** `interrupted; nothing was started`, exit 130.
- **Not a terminal:** refused, exit 2.

### Build step for the screens

When this intent is planned, its spec carries a step (or its interface step is amended) that builds these screens to this design. The step:

- reuses the shared question code in `internal/surface/cli/ask` (key decoding, the key line, the interrupt exit) and the finished-run summary in `internal/surface/cli/summary`, rather than drawing a second private copy of either; where the shared code cannot yet draw a rule above (its multi-select still draws the cursor as an inverted bar), the step changes the shared code, not this command alone;
- is proven by tests that assert the rules: no inverted or highlighted bar on any list; no Back row; exactly one key line per screen, in the wording above for that screen; the yellow `›` and yellow label with a grey note, the blue current tree value, and the green, orange and red pass counts; the red `✗` line on a wrong submit and on a reviewer that is gone; remembered answers after ESC; and every line of every screen, the end screen included, starting at column 0.
- records each try's settings through the route's own reports, after the route-by-route documentation check above, with a test that a setting a route does not expose is stored and shown as not available.

## Evidence (2026-12-14)

The first local-model comparison was run by hand on 14 Dec 2026, on one Apple-silicon machine of the 128 GB class, with its local model server running one local copy at a time. It shows what this intent can count on and what it cannot yet.

- **The plan:** two intents, four local models and three tries each, so 24 local copies, plus six copies on the subscription host still to make. Reviews were still waiting when the evidence was written.
- **Pace:** two copies finished in the first 3 h 45 min, and a third had passed 85 minutes. A local copy takes about 1 to 1.5 hours, so 24 copies take roughly 30 hours. A full local comparison is an overnight-and-more job, not an afternoon one. This bears directly on the press release's assumption of 2 to 4 hours for a small experiment: with local builders it does not hold, and the Start screen's estimate is built from the per-copy figure instead.
- **Load,** sampled every 15 seconds for nearly four hours: free memory never fell below 42% (about 57% on average); nothing was swapped out; the GPU ran at about 95% on average with peaks at 100%; GPU memory averaged 45 GB and peaked at 65 GB; the model server held about 24 GB, peaking at 26 GB; the one-minute load average sat near 9, with one brief spike during a burst of test runs.
- **What is feasible:** one local model at a time runs without swapping and leaves memory headroom, alongside ordinary work. That is the safe default. The GPU is already saturated, so a second local model at once would compete for it; combining models needs its own test run before it is offered as more than an untested option.
- **What the run had to do by hand,** which this intent removes: the load was recorded by a hand-written sampler, so the run records the eight metrics itself.
- **Not yet known:** pass rates per model (reviews pending) and minutes per model.

Follow-ups the run hit, to be filed as their own records (named here only):

1. Approving and launching are two commands with a run id copied between them by hand.
2. The lab refuses to rebuild at the same commit.
3. Adding a local model needs a hand-written script.
4. There is no built-in load recording; a hand sampler did it.
5. A model with no pin is refused only at plan time, not when it is chosen.
6. The plan screen should print the one command that starts the run.

## Mechanism

> _Prompted (the claim-recording gradient): why the authors expect this to work, as a falsifiable "we expect X because Y" — not the outcome restated. Replace this line with the claim, or with the exact token `None stated.` alone on its line to record the claim as considered and declined._

## Scope Conditions

> _Required (the claim-recording gradient): the population, platform, scale, or assumptions this claim holds under, one per top-level bullet — `abcd intent plan` stamps each with a persistent identity. Replace this line with those bullets, or with the exact token `None stated.` alone on its line._

## Acceptance Criteria

- **Given** a person runs `abcd experiment` in a terminal, **when** they step through every screen on each path (Random, Repeat and Manual), go back with ESC, submit a tick list with nothing ticked, open an earlier run's details, and start, **then** every screen matches the approved design in "What It Looks Like": the step tree header with only the current value blue, a yellow `›` and yellow label with a grey note on the cursor's row and no inverted bar, no Back row, exactly one key line in that screen's wording, a red `✗` line on the wrong submit, earlier answers kept after ESC, the reviewer kept on Repeat unless it is gone, and every line of every screen, the end screen included, starting at the left edge; ESC on the first step ends with exit 0, Ctrl-C with exit 130, and a run with no terminal is refused with exit 2.

- **Given** an experiment with a reviewer and builders on different routes, some of whose models take a thinking level and some not, **when** the person sets a level per model and the run completes, **then** the Thinking step offered each model only the levels it supports and showed `not available` for a model without one, every try's record holds the thinking level, temperature, top-p, top-k, seed, maximum output tokens and context length, plus quantisation and model server version for a local model or the model snapshot for a cloud one, each either as the route reported or accepted it or as not available, and the details screen shows them in a Settings row per model.

## Open Questions

_None recorded yet._

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
