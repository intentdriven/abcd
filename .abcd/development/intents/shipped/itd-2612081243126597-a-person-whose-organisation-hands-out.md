---
id: itd-2612081243126597
slug: a-person-whose-organisation-hands-out
spec_id: spc-2612081304326083
kind: standalone
suggested_kind: null
reclassification_history: []
builds_on: []
refines: [itd-2609081951381895]
related_adrs: [adr-2612081302311943, adr-2609300107513982]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# abcd calls Gemini on Vertex AI with a Vertex key

## Press Release

> A person whose organisation hands out Vertex AI keys, not Gemini API keys, connects abcd to Gemini with the key they already have. They run abcd ahoy connect for a Vertex provider, naming their Google Cloud project, a location and the Gemini model, paste the key once into the keychain, and abcd checks it with one small call to Vertex AI before it writes anything. From then on abcd's single-answer steps that the person routes to that provider, the judgements such as the drain's check of whether an issue needs a person, and the cold-reading roles, call Gemini on Vertex AI with that key. The key goes to Google's Vertex address and nowhere else, and each call's receipt names the model and counts its tokens as an OpenAI-compatible provider's does. The drain's builder and reviewers keep running in their own agent harness, which this key does not reach.

## Why This Matters

> abcd's API adapter speaks only the OpenAI-compatible protocol, which Google offers on Vertex AI only behind an OAuth sign-in, not a key. A person whose organisation issues Vertex keys, and no Gemini API key, therefore has a paid model they are allowed to use and no way to point abcd's judgements or cold readings at it, so that work stays on the host's own subscription. The person also asked that the next provider be easy to add: today a second protocol would mean copying the adapter's trust rules into a second code path, where they can drift. A shared seam with the rules stated once makes this provider, and the next, one adapter and one registry entry.

## Mechanism

> We expect the Vertex key to work for abcd's single-call steps because those steps already reach a model through one call site (the oracle's complete), which sends one brief and reads one answer, and Vertex's generateContent API takes the same brief (a system instruction and one user turn) and returns the same facts (text, finish reason, model version, response id and token counts) under other names. We expect adding the next protocol to stay cheap because the protocol-specific parts (endpoint shape, key header, usage fields) sit behind one interface and the trust rules sit in the configuration reader, which every kind passes through. This would be shown wrong if a judgement or cold-reading call needed something Vertex cannot supply, such as token log probabilities on a Gemini 3 model, or if the Vertex adapter needed a change to the configuration reader's trust rules to work.

## Scope Conditions

- The key is a Vertex AI API key accepted in the x-goog-api-key header, for a Google Cloud project and location the person's organisation has enabled; OAuth and service-account sign-in are out of scope. <!-- cond: cond-2612081304327062 -->
- Only single-call steps are served: the typed judgements and the self-contained cold-reading roles. Runner agents (the drain's builder and reviewers, any build lane) are not, and a runner route to a Vertex provider is refused. <!-- cond: cond-2612081304322537 -->
- The provider block lives in the person's machine layer, as every block that names a key does. <!-- cond: cond-2612081304322251 -->
- Vertex reports token counts and no price, so cost is recorded as not reported. <!-- cond: cond-2612081304328310 -->
- Proof runs against local fakes of Vertex's HTTP API; a live call to Vertex costs money and is the person's to make. <!-- cond: cond-2612081304328066 -->

## SOTA

Surveyed on 2026-12-08 from Google's Vertex AI documentation (the express-mode API reference and the system-parameters page), recorded in the plan this spec was written from.

- **Vertex's OpenAI-compatible endpoint.** It would let the existing adapter serve Gemini unchanged, but it takes an OAuth access token, not an API key, so it does not serve a person who holds only a Vertex key. Not taken.
- **Google's Gen AI SDK for Go.** A maintained client that speaks Vertex with an API key. Not taken: it is a new dependency, which needs the person's sign-off, and the wire abcd needs (one streamed generateContent call, one header, a handful of response fields) is small enough to hold natively under the trust rules the existing adapter already proves.
- **A translating gateway** (a local proxy that speaks the OpenAI protocol to abcd and Vertex to Google). Not taken as the path: it is another process the person must run and trust with the key; a person who already runs one can point an OpenAI-compatible block at it today, and dcn-2612081302171306 allows the same for a Vertex block.
- **Path taken: 2, a native floor with a seam.** A small native Vertex adapter behind a shared model-API interface and kind registry, so a later SDK or a third protocol replaces or adds one adapter without touching the trust rules.

## Acceptance Criteria

- **Given** a Vertex key and `abcd ahoy connect work-gemini --api vertex --project my-proj --model gemini-2.5-flash --home keychain`, **when** Vertex answers the one small verify call, **then** the key is in the keychain, the machine configuration holds a block with api `vertex`, the derived global address `https://aiplatform.googleapis.com/v1/projects/my-proj/locations/global`, the key's name and the model, and the request carried the key only in the `x-goog-api-key` header, never in the address or the body.
- **Given** the same command, **when** Vertex answers the verify call with 403 or 404 and echoes the key in its message, **then** nothing is written, and the refusal quotes Vertex's message with the key scrubbed and names what to check (that the key is enabled for this project and location, or that the model exists there).
- **Given** `--api vertex` with no `--model`, **when** the command runs, **then** it is refused before the key is asked for, naming `--model`, since a Vertex key cannot list models.
- **Given** a Vertex block in the machine layer and a judgement type or a cold-reading role routed to it, **when** that step runs, **then** one streamed call goes to the pinned address, and the receipt names the provider, the model asked for and the model Vertex reports, the response id, the finish reason and the token counts, with cost recorded as not reported.
- **Given** a repository's configuration that declares a Vertex block, or routes a role to a keyed Vertex block, **when** the configuration is read, **then** it is refused or skipped exactly as an OpenAI-compatible block or route would be.
- **Given** a Vertex block that names `pins`, `read_generation`, `stream_usage` or `logprob_models`, or a `base_url` of neither Vertex path shape (`/v1` or `/v1/projects/<id>/locations/<loc>`), or plain http to another machine, **when** the configuration is read, **then** it is refused, naming the member and why.
- **Given** a runner route (a model a runner agent is pointed at) to a Vertex provider, **when** the configuration is read, **then** it is refused, naming the provider's kind and saying that runner agents carry their own harness configuration.
- **Given** a Vertex call that is answered with a redirect, or a Vertex address that cannot be reached, **when** the step runs, **then** the redirect is refused unfollowed and the step falls back to the host harness as an OpenAI-compatible provider's failure does today.
- **Given** every existing provider block, which names no `api` member, **when** any command reads or calls it, **then** its behaviour, receipts and refusals are unchanged.

## Open Questions

- resolved: Which of abcd's steps a Vertex key serves. Settled on 2026-12-08 by dcn-2612081252049465: the single-call steps only, behind a shared adapter seam; a runner route to a Vertex provider is refused, and the builder and reviewers on Gemini are the separate draft itd-2612081252093459.
- resolved: What a Vertex call's receipt says about cost. Settled on 2026-12-08 by dcn-2612081302100738: not reported, with no price table.
- resolved: Whether a Vertex block's address may be hand-edited to a non-Google https gateway. Settled on 2026-12-08 by dcn-2612081302171306: yes, on the same terms as an OpenAI-compatible block; connect writes only Google's address. Note of 2026-12-11: the shipped connect also takes a gateway's base URL of the Vertex shape in place of the project and location (adr-2612081302311943).

## Decisions

- dcn-2612081252049465: single-call steps only, behind a shared adapter seam; runner routes to a Vertex provider are refused.
- dcn-2612081302100738: cost recorded as not reported; no price table.
- dcn-2612081302171306: a hand-edited https gateway address is allowed, as for OpenAI-compatible blocks.
- adr-2612081302311943 (accepted): a provider block names its API kind, and every kind is held to the allowlist, the machine layer and the pinned address, sending the key only in its own header; brief invariant 29 states it.

## What's Out of Scope

- The drain's builder and reviewers, and any build lane, on Gemini: they run as runner agents with their own harness configuration; that is itd-2612081252093459.
- OAuth or service-account sign-in, and Vertex's OpenAI-compatible endpoint, which needs OAuth.
- A price table or a Cloud Billing read for Vertex cost.
- Token log probabilities on Vertex, which Gemini 3 models no longer return; the judge's log-probability path stays OpenAI-compatible only.
- `ahoy connect --guide` and keyless model listing for Vertex.

## Decomposition

| Part | Type | Home |
| --- | --- | --- |
| Gemini on Vertex with an organisation's key: connect, dispatch, judgements, receipts | capability | this intent |
| A block names its API kind; every kind held to the same trust rules; the key only in the kind's header to the pinned address | trust rule | adr-2612081302311943, extending adr-2609300107513982, and brief invariant 29 |
| The model-API seam, the kind registry, the shared wire helpers | plumbing | the brief's adapters chapter and internal/README.md, spec steps 1 to 3 |
| The drain's builder and reviewers on Vertex through a runner | later capability | the draft itd-2612081252093459 |

Verdict: SPLIT. Graded in the decomposition-calibration note.

## Typed Links

- refines itd-2609081951381895 (the OpenAI-compatible API adapter): this intent adds a second wire protocol to that adapter's provider blocks.
- touches itd-2609221009495079 (typed judgements through a decision adapter, shipped): its judgement route is the main single-call step a Vertex block serves, and its receipts gain a provider kind. No builds_on edge is declared, since that intent is shipped and does not depend on this one.

## Audit Notes

<!-- abcd-review: OWED receipt=rcp-dd29c5c4ba74 -->
Fidelity review OWED (receipt rcp-dd29c5c4ba74).
<!-- abcd-review-end receipt=rcp-dd29c5c4ba74 -->
