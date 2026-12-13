---
id: itd-2612131718202044
slug: a-person-compares-builders-on-the-drain
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2610161733316518]
related_intents: [itd-2612100707088457, itd-2612100728152309]
related_issues: [iss-2612131720077122, iss-2610161734428291, iss-2610240932215918, iss-2610230716454430]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A person compares builders on ledger issues with the model matrix

## Press Release

> A person compares builders on the drain's own work with the model matrix. They pick a few open issues from their ledger, name one builder on their subscription harness and one on a local server they connected with abcd ahoy connect, put a stronger model on review, and start one matrix run. abcd gives every copy the issue's remedy to build from the same frozen commit, launches both builders as runner cells, pins the local model from what the connection recorded and what the server reports, and has the reviewer judge each copy without knowing who wrote it. Nothing lands, and the issues stay open for the drain. The report shows, for each builder, how often its fix passed tests it never saw on the kind of work the drain actually does, so moving small fixes to the local model is a measured choice rather than a guess. "I wanted to know whether the model on my own machine could take the small fixes off my subscription," said Iris, a product thinker. "I named four issues and two builders, and the table told me which fixes it could carry."

## Why This Matters

> On 13 December the person asked to compare a subscription builder with a local model's builder, both reviewed by a stronger subscription model, on the same ledger issues, using the model matrix (itd-2610161733316518). Preparing that run found three places where the matrix as built cannot do it, even after the person connected the local server as a provider:
>
> 1. **A code task can name only an intent.** The declaration refuses an issue id: "a code task names its intent (itd-<N>)" (`internal/core/matrix/declaration.go`, the `intentRe` check), and the copy's brief says "Build the change itd-N asks for" (`internal/core/matrix/handoff.go`, `copyBrief`). The drain's work is issues, so the comparison the person wants cannot be declared. The technical facilitator decided the matrix accepts issue tasks (dcn-2612131718112694).
> 2. **Connecting a local server does not make it a matrix cell.** A local cell needs a pin on its provider block: runtime and its version, the weights' SHA-256, quantisation, context length and KV-cache type (`internal/core/matrix/plan.go`: "the local model ... has no pin"). The pin fields and the server probe exist (iss-2610161734428291, resolved), but `abcd ahoy connect` writes only the provider block (`internal/core/oracle/connect.go`, `writeProviderBlock`), so a person who has just connected a local server is still refused, and must hand-edit their machine file with values they have to find themselves. The person's wider need is iss-2612131720077122: `ahoy connect` keeps several local and API models side by side, checks that each loads and answers, pins the local ones, and lets the matrix, the drain, a build and a review pick any of them by provider and model; this gap is the matrix's share of it.
> 3. **A subscription model cannot be a runner cell outside a drive.** A subscription route of the harness's own vendor (for example `anthropic/...` on the claude harness, with no API key) is admitted by name only on a drive's walled launch (`internal/core/runner/config.go`, `admitModelFor` and `byName`); elsewhere a runner route needs a configured provider block. So the subscription builder and reviewer can only be host cells, which the host steps by hand and whose isolation the report can assert but not prove. The claude runner's key-only rule outside a drive is the open iss-2610240932215918.
>
> Together they gate the local-model comparison the person asked for.

## Mechanism

We expect the matrix to compare builders on issues as fairly as on intents because a copy is already a frozen commit plus a brief, judged by tests and reviewers outside the clone; an open issue whose remedy names one change is a brief of the same shape, and its `found_at` and remedy give the hidden tests their target as an intent's spec does. We expect a connected local server to become a cell without hand-editing because the pin's fields are already defined and the server is already probed before a pinned route is used, so the connection can record what the probe reports and ask only for what no runtime reports. We expect a subscription runner cell to measure the same model and harness pairing as a host cell, with isolation proven rather than asserted, because a drive's walled launch already runs the claude harness on the person's own login. This would be shown wrong if copies of one issue differed more by how each builder read a loose remedy than by model, so the spread within a cell swamps the difference between cells, or if a subscription runner cell outside a drive could not be sealed the way the drive's wall seals it.

## Scope Conditions

- An issue task is an issue open at the frozen commit whose remedy names one change, without options to choose between and without a ruling it waits on; the run reserves, resolves and edits no issue, and lands nothing (decision 3 of itd-2610161733316518).
- The local pin lives in the person's own machine layer; each field is read from the server or given by the person, and a field neither supplies is named as missing, never guessed.
- A subscription cell runs only the vendor's own unmodified harness under the person's own login, where the vendor allows that, with the same isolation as a drive's walled launch; nothing reads, mints or stores the subscription's credential.
- One machine serves the local model and the run, under the matrix's load cap and one local server at a time, as itd-2610161733316518 already sets out.

## Acceptance Criteria

Seen by the person:

- **Given** a matrix declaration whose code task names an issue (iss-N) open at the frozen commit, **when** the person plans the run, **then** the plan accepts it and shows the issue as the task, and each copy's brief asks its builder to build that issue's remedy in its clone; after the run the issue is still open, unreserved and unchanged.
- **Given** a code task naming an issue that is not open at the frozen commit, or no such issue, **when** the person plans the run, **then** the plan is refused, naming the issue and the folder it was found in, or that it was not found.
- **Given** a local server the person connects with `abcd ahoy connect`, **when** the connection finishes, **then** the provider block holds a pin for each model the person allowed, with the runtime and its version, the weights' checksum, the quantisation, the context length and the KV-cache type, each field read from the server or confirmed by the person, and any field neither could supply is named with what to run to find it.
- **Given** a local cell whose provider block has no pin, **when** the person plans the matrix, **then** the plan reads what the server reports and names only the pin fields the person must still give, rather than refusing the whole cell without them.
- **Given** a subscription model on its own harness (for example a Sonnet builder or an Opus reviewer on the claude harness, with no API key), **when** the person names it as a runner cell in a matrix outside a drive, **then** the plan accepts it, the launch runs it on the person's own login under the drive's isolation, and the run record names the route as a subscription harness.
- **Given** a run with a subscription builder, a local builder and a stronger subscription reviewer on the same issues, **when** the person opens the report, **then** it compares the two builders as model-plus-harness on those issues, with each one's pass rate on the hidden tests and the reviewer's blind findings.

Technical, as one list:

- **Given** a subscription runner cell whose isolation cannot be shown at launch (anything loaded outside the expected set), **when** it would start, **then** it is refused as that cell's failure and never falls back to the host.
- **Given** a pin field the connection read from the server, **when** the matrix runs, **then** the server is probed again before the cell starts and a mismatch refuses the cell, naming the field.

## Decomposition

The routing, decided by the technical facilitator on 13 December at the person's request (the three gaps are capabilities, so one intent):

| Part | Type | Home |
| --- | --- | --- |
| a code task may name an issue, its copy building the remedy | capability | this intent; the decision is dcn-2612131718112694 |
| connecting a local server writes, or the matrix reads, the local pin | capability | this intent |
| a subscription model on its harness as a runner cell outside a drive | capability | this intent |
| the claude runner may run on a subscription outside a drive | trust rule | the open iss-2610240932215918 and the ruling it waits on |

Verdict: FILE-AS-IS. Typed links: builds on itd-2610161733316518. Advisory reversal flags, for the person to confirm and not applied: the third part reverses, for a matrix runner cell, the key-only rule for the claude runner (ruling RN2, dcn-2610020000000016), as iss-2610240932215918 asks; and the first part widens itd-2610161733316518's scope condition that a code task has a public interface in its spec, since an issue has no spec. The subscription half overlaps the draft itd-2612100728152309 (any role on any route per context); this intent is the matrix's case of it and either may absorb the other when one is planned.

## Open Questions

- Does an issue task need a stated remedy shape (one change, a named test) that the declaration can check, or is the person's choice of issue enough?
- Does `ahoy connect` write the pin itself, or does the matrix read the server each time and keep the pin only in the run's record?

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
