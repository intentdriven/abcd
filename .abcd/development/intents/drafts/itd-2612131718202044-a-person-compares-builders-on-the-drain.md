---
id: itd-2612131718202044
slug: a-person-compares-builders-on-the-drain
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2610161733316518]
related_intents: [itd-2612100707088457, itd-2612100728152309]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A person compares builders on ledger issues with the model matrix

## Press Release

> A person compares builders on the drain's own work with the model matrix. They pick a few issues the drain could take from their ledger, name one builder on their subscription harness and one on a local server they connected with abcd ahoy connect, put a stronger model on review, and start one matrix run. abcd gives every copy the issue's remedy to build from the same frozen commit, launches both builders as runner cells, pins the local model from what the connection recorded, and has the reviewer judge each copy without knowing who wrote it. Nothing lands, and the run takes no reservation and writes nothing to the ledger, so the drain carries on as before. The report shows, for each builder, how often its fix passed tests it never saw on the issues named, or the smallest difference the run could have detected, so moving small fixes to the local model rests on evidence rather than a guess. "I wanted to know whether the model on my own machine could take the small fixes off my subscription," said Iris, a product thinker. "I named four issues and two builders, and the table told me how close it came, and how many more runs it would take to be sure."

## Why This Matters

> On 13 December the person asked to compare a subscription builder with a local model's builder, both reviewed by a stronger subscription model, on the same ledger issues, using the model matrix (itd-2610161733316518). Preparing that run found three places where the matrix as built cannot do it, even after the person connected the local server as a provider:
>
> 1. **A code task can name only an intent.** The declaration refuses an issue id: "a code task names its intent (itd-<N>)" (`internal/core/matrix/declaration.go`, the `intentRe` check, checked again in `trial.go`), and the copy's brief says "Build the change itd-N asks for" (`internal/core/matrix/handoff.go`, `copyBrief`). The drain's work is issues, so the comparison the person wants cannot be declared. The technical facilitator decided the matrix accepts issue tasks (dcn-2612131718112694).
> 2. **Connecting a local server does not make it a matrix cell.** A local cell needs a pin on its provider block: runtime and its version, the weights' SHA-256 (and, for llama.cpp, which reports no digest, also the weights file's name), quantisation, context length and KV-cache type (`internal/core/matrix/plan.go`: "the local model ... has no pin"; the fields `internal/core/oracle/localpin.go` requires). The pin fields and the server probe exist (iss-2610161734428291, resolved), but `abcd ahoy connect` writes only the provider block (`internal/core/oracle/connect.go`, `writeProviderBlock`), so a person who has just connected a local server is still refused, and must hand-edit their machine file with values they have to find themselves. The person's wider need is iss-2612131720077122: `ahoy connect` keeps several local and API models side by side, checks that each loads and answers, pins the local ones, and lets the matrix, the drain, a build and a review pick any of them by provider and model; this gap is the matrix's share of it.
> 3. **A subscription model cannot be a runner cell outside a drive.** The matrix checks each runner cell's route through the per-invocation route override, which refuses a model whose provider has no configured block (`internal/core/runner/config.go`, `OverrideCell`), and then through the provider allowlist (`internal/core/matrix/plan.go`, `api.Admit`). A subscription route of the harness's own vendor (for example `anthropic/...` on the claude harness, with no API key) is admitted by name only on a drive's walled launch (`admitModelFor` and `byName` in the same runner file). So the subscription builder and reviewer can only be host cells, which the host steps by hand and whose isolation the report can assert but not prove. The claude runner's key-only rule outside a drive is the open iss-2610240932215918.
>
> Together they gate the local-model comparison the person asked for. A builder on an API-only model with no harness at all is a separate draft, itd-2612100707088457; this intent keeps every builder on a harness.

## Mechanism

We expect the matrix to compare builders on issues as fairly as on intents because a copy is already a frozen commit plus a brief, judged by tests and reviewers outside the clone; an issue the drain would take has a single remedy and a `found_at`, which give the brief its change and the hidden tests their target as an intent's spec does. We expect a connected local server to become a cell without hand-editing because the pin's fields are already defined and the server is already probed before a pinned route is used, so the connection can record what the probe reports and ask the person only for what no runtime reports. We expect a subscription runner cell to measure the same model and harness pairing as a host cell, with isolation proven rather than asserted, because a drive's walled launch already runs the claude harness on the person's own login. This would be shown wrong if copies of one issue differed more by how each builder read a remedy than by model, so the spread within a cell swamps the difference between cells, or if a subscription runner cell outside a drive could not be sealed the way the drive's wall seals it.

## Scope Conditions

- An issue task is an issue the repository's drain rule finds eligible at the frozen commit, the same test the drain itself applies (`internal/core/capture/eligible.go`); the run reserves, resolves and edits no issue, and lands nothing (decision 3 of itd-2610161733316518).
- An issue task's hidden tests are written before the run, as decision 9 of itd-2610161733316518 sets out, from the issue's remedy and `found_at` in place of acceptance criteria, using only identifiers that exist at the frozen commit and that the remedy does not ask to change.
- The local pin lives in the person's own machine layer; each field is read from the server or given by the person, and a field neither supplies is named as missing, never guessed. The plan reads configuration only: any reading of the server happens inside the run the person consented to (decision 12 of itd-2610161733316518).
- A subscription cell runs only the vendor's own unmodified harness under the person's own login, where the vendor allows that, under the same conditions as a drive's walled launch; nothing reads, mints or stores the subscription's credential.
- One machine serves the local model and the run, under the matrix's load cap and one local server at a time, as itd-2610161733316518 already sets out.

## Acceptance Criteria

Seen by the person:

- **Given** a matrix declaration whose code task names an issue (iss-N) the drain rule finds eligible at the frozen commit, **when** the person plans the run, **then** the plan accepts it and shows the issue as the task, and each copy's brief asks its builder to build that issue's remedy in its clone; the run takes no reservation and writes nothing to the issue ledger.
- **Given** a code task naming an issue the drain rule does not find eligible at the frozen commit, or no such issue, **when** the person plans the run, **then** the plan is refused, naming the issue and the drain rule's reason, or that it was not found.
- **Given** a local server the person connects with `abcd ahoy connect`, **when** the connection finishes, **then** each model the person allowed has a whole pin (the runtime and its version, the weights' checksum and, for llama.cpp, also the weights file's name, the quantisation, the context length and the KV-cache type), each field read from the server or confirmed by the person; when any field is missing, no pin is written for that model and the missing fields are named with what to run to find them.
- **Given** a local cell whose model has no pin, **when** the person plans the matrix, **then** the plan, reading configuration only, names the pin fields still missing and how to add them, and starts nothing.
- **Given** the ruling iss-2610240932215918 waits on has been given for a matrix cell, and a subscription model on its own harness (for example a Sonnet builder or an Opus reviewer on the claude harness, with no API key), **when** the person names it as a runner cell in a matrix outside a drive, **then** the plan accepts it, the launch runs it on the person's own login under the drive's wall conditions, and the run record names the route as a subscription harness.
- **Given** a run with a subscription builder, a local builder and a stronger subscription reviewer on the same issues, **when** the person opens the report, **then** it compares the two builders as model-plus-harness on those issues, with each one's pass rate on the hidden tests and the reviewer's blind findings.

Technical, as one list:

- **Given** a subscription runner cell whose isolation cannot be shown at launch (anything loaded outside the expected set), **when** it would start, **then** it is refused as that cell's failure and never falls back to the host.
- **Given** an issue task's copy, **when** it is scored, **then** a copy that fails to build, on its own or once the hidden tests are added, counts as a failed fix, as every copy is scored by the test command's exit status, and the report shows the build error beside it.

## Decomposition

The routing, decided by the technical facilitator on 13 December at the person's request (the three gaps are capabilities, so one intent):

| Part | Type | Home |
| --- | --- | --- |
| a code task may name an issue, its copy building the remedy | capability | this intent; the decision is dcn-2612131718112694 |
| connecting a local server writes the local pin | capability | this intent |
| a subscription model on its harness as a runner cell outside a drive | capability | this intent |
| the claude runner may run on a subscription outside a drive | trust rule | the open iss-2610240932215918 and the ruling it waits on |

Verdict: FILE-AS-IS. Typed links: builds on itd-2610161733316518. Advisory reversal flags, for the person to confirm and not applied:

- The third part reverses, for a matrix runner cell, the key-only rule for the claude runner (ruling RN2, dcn-2610020000000016), as iss-2610240932215918 asks. The drive's narrowing of RN2 (adr-2610222222326104, and the product thinker's ruling dcn-2610230716408975) set the conditions of a subscription launch for the drive only: abcd's guard inside, one walled login per account, a start the person typed in a terminal. A matrix cell would need the same conditions or a ruling of its own.
- The third part also reverses, for a frontier model on its own harness, the product thinker's decision 2 of itd-2610161733316518 (frontier models run on the host only) and its scope condition cond-2610161949555623 (host models in the host's harness, every other model in the opencode runner). dcn-2610280852471625 already admits an API-key claude-runner cell, so the condition is loosened, not yet reversed.
- The first part widens itd-2610161733316518's scope condition cond-2610161949553740, that a code task has a public interface in its spec: an issue has no spec, and the hidden-test condition above stands in for it.

The subscription half overlaps the draft itd-2612100728152309 (any role on any route per context); this intent is the matrix's case of it and either may absorb the other when one is planned.

On 2026-12-16 the technical facilitator moved the third part, for the one command `abcd experiment`, to itd-2612141509467149 (dcn-2612160134342588), whose spec plans it under the drive's wall and waits for the product thinker's yes. When this intent is planned, what is left of that part is the lab's own verbs.

## Open Questions

- Does a matrix cell on a subscription harness take the drive's wall as it is (a walled login, a start typed in a terminal), or does the matrix's own consent screen stand in for the typed start?

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
