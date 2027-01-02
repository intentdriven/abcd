---
id: itd-2612241131523235
slug: a-person-points-one-of-a-build-s-two
spec_id: spc-2612281014127771
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609081951381895, itd-2612081243126597, itd-6]
refines: [itd-2612100728152309]
related_intents: [itd-2612081252093459, itd-2612090324132384, itd-2612090324148809, itd-2612100707088457, itd-2609301918174237, itd-2612181618023425, itd-2612161234177016, itd-2612161413391767, itd-2612241549284040, itd-2612232132490271, itd-2612261157257321, itd-2611251809580662]
related_adrs: [adr-2612100728170293, adr-2611011231015519, adr-2612081302311943, adr-2610222222326104, adr-2612261157312670]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A connected model can be one of a change's reviewers, with no coding tool

## Press Release

> Each change abcd builds is read for its code and for its security, by one or two reviewers apiece. A model you connect can now be one of those reviewers, provided abcd can show that it is not a model that wrote the change. You name it once in your own settings, with the place it takes, and install nothing. Gemini on Vertex comes first, after you have allowed that provider and given it a spending limit; what it is sent, and how much, you can set project by project. A model served from your own computer follows. abcd puts the whole review into one request, hides the secrets it finds, and files the answer like any other verdict. The model receives text and nothing else, so it can neither run nor edit. Where a rule forbids sending a change, your host session reviews it as it always has. Where something outside the change stops abcd sending it, the review waits and leaves once that is put right. Where the change itself cannot go, or it was sent and nothing usable came back, it is held: you hear why and what would move it, and nobody else takes it over.

## Why This Matters

> A reviewer from another model family notices what the writer's family passes over, and each review done elsewhere leaves subscription time for building. Without this, every further family needs a coding tool of its own, wired in and fenced off, and each is a separate piece of work.
>
> Two parts of abcd already do most of the job and have never met:
>
> - On a finished branch a person can run `abcd land review`: one call to a connected provider, secrets hidden, private names and embargoed text refused (`internal/core/landreview/landreview.go`). No build calls it.
> - The loop can already write a complete review as a single request and file the reply through the usual receipt (`reviewRequest` and `DriveReview`, `internal/core/implement/loop/validate.go`).
>
> The work is the join: a build gives one reviewer's place to a connected provider by the same code the hand-run review runs. In the person's order for other vendors' models, Vertex reviews lead (dcn-2612261027286072). Today only a change landed by hand can have one.

## Mechanism

We expect most reviews that fall due for the connected model to return a verdict the landing accepts, from one request each, because the loop already writes its reviews in that form and providers already answer the hand-run review with such verdicts. The count, over the first twenty lanes reviewed this way, takes in every review that fell due for the model, those still waiting and those never sent among them. It would be shown wrong if most of them never produce a usable verdict, or if most of the model's blocking findings are turned down in the fix round with a reason.

## Scope Conditions

- The model sits behind a provider block in the person's own settings, of the OpenAI-compatible or the Vertex kind. <!-- cond: cond-2612281014124423 -->
- The person's own settings name the model, the role (code or security) and, where that role has two reviewers, which place it takes. Only that one reviewer is replaced. Its verdict is filed at the class of the place (dcn-2612261027216809, dcn-2612261235131809). <!-- cond: cond-2612281014129836 -->
- The lane is one a session steps with `abcd implement step`: a build, or a drain that a session started. The unattended drive (adr-2610222222326104) sends nothing to the connected model. <!-- cond: cond-2612281014122023 -->
- The request is prepared as the hand-run review prepares its own (iss-2612241043273192): the diff travels whole, a very large or generated file travels as the parts that changed, and the model is told which. <!-- cond: cond-2612281014124051 -->
- The model starts its answer within the wait the person's setting allows, ten minutes unless raised and never above thirty (dcn-2612280908257161). <!-- cond: cond-2612281014129133 -->
- A server on the person's own computer is one whose served context abcd can confirm before anything is sent. <!-- cond: cond-2612281014123762 -->

## Acceptance Criteria

The technical facilitator proposed these between 24 and 28 December 2026. On 26 December the product thinker ruled three of the points under them: the files may go to another company (dcn-2612261027202216), the model has its own setting (dcn-2612261027216809), and a review it fails to deliver is held (dcn-2612261027243091). Nothing else here has the product thinker's word. The facilitator alone read the naming as placing the model in a class, drew the line between the host, waiting and holding (dcn-2612261157484685, dcn-2612280908229848) and added the checks repeated before each request (dcn-2612261157473954).

Two words have one sense each. A review **waits** when nothing has been sent and what stops it lies outside the change: every ordinary step judges it again and sends it as soon as all rules are met. A review is **held** when it will not move on its own: a request went out and brought back no usable review, or nothing can go because of the change itself.

Before a kind of provider is admitted:

- **Given** the person's setting names a provider of a kind that no step has yet admitted, **when** a run starts and its reviews fall due, **then** nothing is sent, the run starts and its reviews run as they do today, and abcd says the setting is not yet in use (dcn-2612280908277730, dcn-2612280940008445). The criteria below hold for an admitted provider, save the one on flags and environment variables, which holds whatever is admitted.

What is set up, and what goes:

- **Given** the person's own settings name a connected provider, a model and one reviewer of one role, and no rule below stands against it, **when** the lane's reviews fall due, **then** one review request for that reviewer goes to that provider, with nothing before it but a size check that carries no more than the request itself.
- **Given** a role that runs two reviewers, **when** the reviews fall due, **then** the connected model stands in for the named one only, and every other reviewer of both roles keeps its model and route.
- **Given** a model name the provider reports, **when** it is compared with the one the person's setting names, **then** they are compared as the hand-run review compares models, so a dated or suffixed spelling of one model is not another model (dcn-2612280940008445).
- **Given** a usable verdict from the connected model, **when** it is filed, **then** it counts toward the two a landing needs, through the ordinary receipt, at the class of the place taken and never below it.
- **Given** a reviewer's place handed out to the connected model, **when** a return for it comes from anywhere but abcd's call to that model, whether before sending, while the request is out, after a step was cut short or while the review is held, **then** abcd turns it away with the reason, and a file found where the verdict is expected does not stand in for the model's answer (dcn-2612281053259570).
- **Given** a review request, **when** it is composed, **then** it carries the role's instructions, the lane's title, branch, brief, reports and resolution notes, its commit messages, the diff and the touched files as the reviewed commit has them, and offers the model no tool.
- **Given** a review request, **when** it is composed, **then** it states an upper limit on the answer of 65536 tokens, any reasoning counted, never above the model's largest listed output, and on a server on this computer never above what the confirmed context leaves (dcn-2612280935503964).
- **Given** a server on this computer whose context holds the request and the answer together and is larger than 16384 tokens, **when** the request is fitted, **then** at least 16384 tokens stay free for the answer, and a change that cannot be fitted so counts as too large (dcn-2612281002418579).
- **Given** a secret other than a private key that abcd's scanner finds in anything the lane contributes, **when** the request is sent, **then** a placeholder stands where the secret was.
- **Given** a change whose files do not all fit whole, **when** the request is prepared, **then** files travel in part until it fits the smallest of the limit on one whole request, the person's size cap and the model's context, less the room kept for the answer where the context holds both, and the diff is never cut (dcn-2612280908234382, dcn-2612281002418579).
- **Given** a provider on another computer, **when** the request is prepared, **then** it carries only the parts on this reviewer's list and stays within the cap in force. The list is abcd's own unless the person's settings widen or narrow it for the project (dcn-2610020000000022). The cap is the project's, else the person's default (dcn-2610020000000023), and never above the limit on one whole request. A repository that sets either is warned and ignored. A part left out that is not a changed file is named to the model; a changed file left out holds the review, as below.

A run does not start where it cannot keep these rules:

- **Given** a run that would send to the connected model, **when** it starts and the model's name cannot be compared with any other, or matches a writer the run already knows, or the setting names a place the role does not run, or names neither of two, or both roles would be left with no reviewer able to open files, **then** the start is refused with the cause and the change that removes it, and nothing has been built or sent (dcn-2612261235149370, dcn-2612261157562447, dcn-2612280908059111, dcn-2612280935497933).
- **Given** a writer whose model is not yet known, **when** the run starts, **then** that refuses nothing: who wrote the change is judged when the review falls due (dcn-2612261157473954, dcn-2612280935497933).
- **Given** a server on the person's own computer that answers but whose served context abcd cannot confirm, **when** the run starts, **then** the start is refused in the same way; **given** one that gives no answer, **then** the run starts and the review waits when it falls due (dcn-2612280908243988).
- **Given** a server on this computer whose confirmed context is no more than 16384 tokens, **when** a run that would use it starts, **then** the start is refused, saying that no review fits in it (dcn-2612281002418579).
- **Given** a provider elsewhere that asks for no key, or that the person has not listed among those that may be sent files, **when** a run that would use it starts, **then** abcd refuses to start it and says which of the two is the cause (dcn-2612261157501697, dcn-2612261235149370).
- **Given** a Vertex block that names no key, or a route that would spend money under no limit abcd enforces (a key with no weekly limit; a keyed provider of the OpenAI-compatible kind, on this computer or off it), **when** a run that would use it starts, **then** abcd refuses to start it and names the setting to change (dcn-2612261157549652).
- **Given** a day, week or month figure of the person's that is below what the answer limit alone would cost at the model's listed price, **when** a run that would use the model starts and abcd can reckon that cost, **then** the start is refused, naming the figure and saying that no review fits under it (dcn-2612280935503964).
- **Given** the unattended drive, a repository whose own file keeps reviews with the host, or a planning run, **when** it starts, **then** none of the refusals above applies.
- **Given** abcd as this intent leaves it, **when** its flags and environment variables are looked over, **then** none names a connected review; any that is ever added is refused before any launch, in the drive and a planning run too, and the refusal names the role, the route asked for and the person's own file (adr-2612100728170293 point 4, dcn-2612280940003497).

One change can meet more than one of the outcomes below. A writer not yet known is judged first, as for every reviewer, and hands the lane back. Otherwise the host comes first, then the hold, then the wait (dcn-2612280939594092), so a binary key store, secret by its name, is the host's to review.

The lane is handed back:

- **Given** a writer whose model is still not known, **when** the review falls due, **then** nothing is sent and the loop returns the lane, as it already does wherever it cannot show a reviewer to be another model (dcn-2612280935497933).

Nothing is sent, and the host reviews as before:

- **Given** a rule that keeps a change from being sent (it would carry a private name, embargoed material or a file named as a secret file; the scanner finds a private key, a whole one or only a part such as its opening line, a secret that cannot be blanked, or one in a part of a file that is not sent; the settings the scan itself reads are not what the base commit holds; or the repository's own file keeps reviews with the host), **when** its review falls due, **then** nothing is sent, the host gives it, and the record names the rule without repeating the matched text (dcn-2612261157484685, dcn-2612280939588955).
- **Given** no connected review in the person's own file (no setting, or a value found only in a repository's file, which abcd skips with a notice saying where it belongs), **when** the reviews fall due, **then** nothing goes to a connected provider and they run as with none connected (dcn-2612261027347414, adr-2612100728170293).

The review is held:

- **Given** a cause in the change itself (a touched file that cannot travel as text, a change the connected model helped write, one too large even with files in part, or a changed file the person's list leaves out), **when** the review falls due, **then** nothing is sent, the review is held, and the status names the cause and what would move it. No verdict on part of a change is filed (dcn-2612280908229848, dcn-2612280908220836).
- **Given** a request that brings back no usable review (it times out or is interrupted; the answer is cut short or has no single verdict on the commit; no model, or another one, is reported; the reported model wrote some of the change; or abcd cannot run its checks on what came back), **when** abcd has judged the reply, **then** the review is held, never filed as a pass, and any answer is kept with the reason it was not used. Where abcd cannot tell whether the request left, it counts as sent.
- **Given** a held review, **when** an ordinary step runs and the settings are as they were, **then** nothing is sent, neither the session nor a spending limit reached afterwards moves it, and no question about it is put in a session (dcn-2612261027243091, dcn-2612261027362564).
- **Given** a held review, **when** a session gives a step that names it and every rule is met, **then** the model is sent one more request, a new paid call inside the person's limits; where a rule is not met nothing is sent and the review stays held. The unattended drive cannot give that step (dcn-2612261027362564).
- **Given** a waiting or held review, **when** the person's settings take it away from that model, name another model for it, or remove the cause of a hold nothing was sent for, **then** the next step follows the settings as they now stand.
- **Given** a lane a session opened, whose review for the named place is the connected model's (no rule gives the change to the host, the repository's own file keeping reviews there among them) and waits, is held, or first falls due under the unattended drive, **when** the drive reaches it, **then** nothing is sent, no other reviewer takes that place, and the drive passes the lane over to a session (dcn-2612280908243992, dcn-2612280935514314).
- **Given** a lane the unattended drive opened itself, **when** its reviews fall due, **then** none goes to the connected model and the drive reviews it as it does today (dcn-2612280935514314).

The review waits:

- **Given** a review due on the connected model, and something outside the change in the way (a rule of the run's start unmet; an unreachable provider; a check that cannot run; a missing key; a day, week or month limit reached; a price too old to reckon a cost from; or any other refusal by the spending gate; what the change's writers decide is judged above and not here), **when** the lane is stepped, **then** nothing is sent, the review waits, neither the host nor the session takes it, and the status says what it waits for (dcn-2612261157473954, adr-2611011231015519, dcn-2612232204519727).
- **Given** a spending limit that is too low for this review's request and answer limit, however the period turns, **when** the review falls due, **then** it waits, and the status names that limit as smaller than the review needs and promises no new day, week or month (dcn-2612280935503964).
- **Given** a waiting review, **when** an ordinary step finds every rule met, **then** the request is sent with no further yes.

In a drain a session steps:

- **Given** a lane whose connected review waits or is held, **when** the drain passes again, **then** that lane takes no place among the lanes in work and keeps its reservation, the drain carries on with other issues, comes back to a waiting lane at each ordinary pass and to a held one once a deliberate act has moved it, and names each with its reason in what it reports (dcn-2612281002409742).
- **Given** such a lane, **when** it has stood waiting or held, however long and however often it was looked at, **then** none of that counts as a refused step, by number or by time, and the drain does not hand it back (dcn-2612281002409742).
- **Given** three lanes whose connected review waits or is held, **when** the drain would open another, **then** it opens none and says that these are why and what would move each; while any of them remains the drain stays open and is not reported finished (dcn-2612281002409742).

Money:

- **Given** a Vertex review on a block with a key and a weekly limit, **when** a request is about to leave, **then** its worst cost, reckoned from the answer limit the request states, has first been set aside under that key, against every day, week and month figure the person set, and the sum is settled once the call ends (dcn-2612261157549652, dcn-2612280908258358, dcn-2612280935503964).

What is kept:

- **Given** a connected review, finished, waiting or held, **when** the run's record is read, **then** it names the provider, the model asked for, the model that answered, the tokens, the cost where known, the number of secrets hidden, the list and cap applied to a provider elsewhere, and that the reviewer saw only what it was sent. A server on this computer is noted as one that may pass requests on without abcd knowing; a waiting review names what it waits for; a held one gives the reason and the ways it can move.
- **Given** a provider with a key and a stand-in that repeats the key back, **when** a review runs, **then** the key appears in no record, return, log or message.

## What's Out of Scope

- Anyone else taking a connected review over, whether at a spending limit, by a fallback, or by the person's agreement on the screen of itd-2612241549284040: itd-2612261157257321, which builds on this intent.
- A keyless provider that is not on the person's own computer: refused here, and taken up by itd-2612261157257321.
- On a model that has no coding tool, giving a reviewer or a builder files to open or commands to run belongs to itd-2612100707088457.
- Starting another vendor's coding tool (itd-2612081252093459, itd-2612090324132384, itd-2612090324148809). No tool is started here. The opencode route of itd-2612161413391767 is still paused (dcn-2612241135066951), and this intent does not depend on it.
- The unattended drive, which would need an opt-in of its own from the person.
- A spending limit on keyed providers of the OpenAI-compatible kind: iss-2612181504252516. <!-- record-lint: forward-looking -->

## Order of Work

Vertex comes first (dcn-2612280908043090). Each step is small enough for one builder session.

1. A connected review goes out and comes back through a build, against a stand-in provider.
2. What is sent fits, and what must not go stays.
3. The money: set aside before, settled after, recorded.
4. What refuses a run at its start, and what is checked again before each request.
5. Holding and waiting stay put: the step that asks again, the drive, the drain, the record.
6. The person's list of providers and the list and cap for each project.
7. Switching it on for Vertex.
8. A keyless model on the person's own computer.

What waits for what:

- Steps 1 to 6 may be built now. They admit no provider outside tests (dcn-2612280908277730).
- Step 7 waits for the technical facilitator's answer on dcn-2612261027202216, confirmed at the person's terminal, and for adr-2612261157312670 to be accepted. Until then nothing is sent to Vertex for anyone. Its live proof needs the person's own Vertex block and a limit they set.
- Step 8 waits for adr-2612261157312670 to be accepted, since a review that waits or is held is an exception to brief invariant 2. It waits neither for step 7 nor for the answer on dcn-2612261027202216, and whichever of steps 7 and 8 lands first writes that exception into the invariant (dcn-2612280936595848). <!-- record-lint: forward-looking -->
- The first step of the spending ledger is on the default branch. Where its single gate for keyed Vertex calls (spc-2612232334382302, step 2) lands first, step 3 wires no reservation of its own; where it lands later, the gate takes the job over (dcn-2612261157549652).

## Open Questions

_None open for planning. Each question and its answer is listed under Decisions._

## Decisions

Ruled by the product thinker on 26 December 2026:

- A review's files, a private repository's included, may go to another company's model once the person has switched that on (dcn-2612261027202216, which still needs the technical facilitator's answer).
- The model is named by a setting of its own, together with its review (dcn-2612261027216809).
- A review the model fails to deliver, with nothing named to replace it, is held (dcn-2612261027243091).
- Agreement to a different reviewer is given on a settings screen, which itd-2612261157257321 carries (dcn-2612261027252993).
- Among other vendors' work, reviews through Vertex are built first (dcn-2612261027286072).

Decided on auto by the technical facilitator on 26 December:

- No review goes to a connected model by default (dcn-2612261027347414).
- Naming the provider is the opt-in, for a server on this computer too (dcn-2612261027323614).
- A keyed server on this computer spends money and is refused (dcn-2612261027362232).
- A provider elsewhere needs the person's list entry and is bound by their per-project list and cap (dcn-2612261157501697).
- The connected model takes one reviewer's place, never both of a role (dcn-2612261235131809).
- Only a run that would send something can be refused at its start (dcn-2612261235149370), and the start rules are checked again before each request (dcn-2612261157473954).
- The host, a wait or a hold: which applies turns on the rule broken and on whether a request was sent (dcn-2612261157484685).
- A held review moves only by a deliberate act (dcn-2612261027362564).
- At a spending limit the review waits here; moving it to the person's session belongs to the later draft (dcn-2612261027338051).
- Both roles are never left without a reviewer that can open files (dcn-2612261157562447).
- The loop shares the hand-run review's material, and the measure counts every review due (dcn-2612261235178983).
- The weekly limit is enforced through the ledger's reservation (dcn-2612261157549652).

Decided on auto by the technical facilitator on 28 December:

- Vertex is built first and the local model after it (dcn-2612280908043090, which replaces dcn-2612261157523240).
- A build runs the hand-run review's own code for the connected place (dcn-2612280908058985).
- A setting that names no place for a role of two refuses the run (dcn-2612280908059111).
- A cause in the change itself holds the review (dcn-2612280908229848).
- A changed file the person's list leaves out holds it too; no verdict covers part of a change (dcn-2612280908220836).
- Material is fitted to the smallest limit that holds, and the 4 MiB default is dropped (dcn-2612280908234382).
- A local server that does not answer at the start does not stop the run (dcn-2612280908243988).
- The unattended drive neither sends such a review nor lets another take it (dcn-2612280908243992).
- The reservation is booked under the block's key, against all three figures (dcn-2612280908258358).
- One wait can be changed by the person: for the answer to begin (dcn-2612280908257161).
- The setting is `oracle.connected_review` (dcn-2612280908261548).
- No provider is admitted outside tests until the step that switches Vertex on (dcn-2612280908277730).
- A writer not yet known refuses no run; one still unknown when the review is due hands the lane back (dcn-2612280935497933, which replaces that part of dcn-2612261235149370 and keeps dcn-2612261157473954's exception).
- The request states a limit on the answer of 65536 tokens, the cost set aside is reckoned from it, and a figure too low for any review refuses the start (dcn-2612280935503964).
- The drive's rule covers a review first due under it and leaves the drive's own lanes as they are (dcn-2612280935514314).
- The split stays routed as below, a person's confirmation still owed (dcn-2612280935522254).
- The local step does not wait for the confirmation that holds the Vertex switch-on (dcn-2612280936595848).
- A private key, whole or in part, and changed scan settings give the review to the host (dcn-2612280939588955).
- Where outcomes meet, the host comes first, then the hold, then the wait (dcn-2612280939594092).
- No run starts where a flag or an environment variable tries to choose a connected review (dcn-2612280940003497, which narrows dcn-2612261235149370).
- Names are compared as the hand-run review does, each exception takes effect with the first step that relies on it, and the time before admission has its criterion (dcn-2612280940008445).
- A session's drain goes past a waiting or held lane, counts neither against it, and opens no further lane once three stand so (dcn-2612281002409742).
- A server on this computer keeps at least 16384 tokens for the answer, and one with no more context than that is refused (dcn-2612281002418579).
- A place handed to the connected model takes its verdict from abcd's call to it and from nowhere else (dcn-2612281053259570).

Ruled by the product thinker on 1 January 2027, and carried out first for a review started by hand (dcn-2701011446535223):

- A connected model stands where Opus stands in either review: it is handed the role's own page and reads a copy of the project holding the change. `abcd land review` does this for a Vertex block asked for a role: the model reads that copy through three tools abcd answers, and can write, run and reach nothing. Its request prints whole the text of a file of which the diff shows no line, and says how many files of the copy the tools cannot open.
- A build keeps the review the criteria above describe, one request with no tool and one place in a role, until it is changed to match. That change replaces dcn-2612261235131809 and dcn-2612261157562447 for a build, and is not part of the steps below.

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| A connected model gives one reviewer's review of a change | capability | this intent |
| Another reviewer takes a connected review over, and a keyless provider elsewhere | capability | itd-2612261157257321 |
| A change's files to a keyed provider in one call, and no falling back to the host | trust rule | adr-2612261157312670; brief invariant 2 and one new invariant, written by the steps that need them |
| Only the person's own layer makes a route spend | trust rule | adr-2612100728170293 and brief invariant 33, in force |
| The setting, the request's material and the refusals | plumbing | the brief's configuration and adapters chapters, with each step |

Verdict: SPLIT, routed by the technical facilitator on auto. A person's confirmation of the routing is still owed.

## Typed Links

- changes ruling DR5 and dcn-2612162157128120 for this one request (dcn-2612261027202216), and brief invariant 2 for a review that waits or is held (dcn-2612261027243091); both through adr-2612261157312670.
- keeps dcn-2612181440277656 and dcn-2612230812482298: the person places the model that reviews. Whether a review may ever drop to a smaller class is still the person's to answer, and nothing here rests on it.
- refines itd-2612100728152309 as one way of routing a reviewer.
- builds on itd-2609081951381895 and itd-2612081243126597 (the two provider kinds, adr-2612081302311943) and on itd-6 (the loop's one-request review).
- builds on iss-2612241043273192 for how large and generated files travel.
- built upon by itd-2612261157257321.
- related to itd-2612161234177016, whose criterion 23 carries the ruling on limits for every role (dcn-2612162209013414), and to itd-2612232132490271, the ledger and its gate.
- related to itd-2609301918174237: this review follows its list-and-cap setting and its blanking, without its default cap. Its helper kinds do not yet include a code or security reviewer (dcn-2610020000000022, dcn-2610020000000023, dcn-2610020000000025).
- related to itd-2611251809580662, the drain's limit on lanes in work, from which a waiting or held lane is left out here.
- related to itd-2612181618023425, abcd writing every reviewer's brief: whichever lands second takes up the other's.
- related to iss-2612241452503456: today a failed runner can pass its role to the host session, which a failed connected review does only after the person changes their settings.
- related to iss-2612271352433203 and iss-2612261346204567: on very large changes a Gemini review can end with no whole answer, which this intent holds and never files as a pass.

## Audit Notes

_Nothing yet. The intent auditor fills this in once the intent ships._

## Grounds

- pursued: a model the person connected can review a lane from one request well enough to take one reviewer's place, sparing subscription time; shown wrong if, counting every review that fell due for it over the first twenty lanes, waiting and unsent ones included, most never produce a usable verdict, or most of its blocking findings are turned down with a reason
