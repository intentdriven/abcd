# Adapters

Adapters are abcd's **central architectural model**, not peripheral plumbing. No
external tool is a hard dependency (adr-22): every capability abcd could take from
one is instead a **seam over the Go core** — a Go interface, a native default that
ships in the binary, and an optional external plug-in behind the same interface.
abcd runs fully with none of the external tools installed; a present tool is an
upgrade the seam keeps cheap, never a floor abcd stands on.

Consumers in `internal/core` depend on the **interface**, never on a vendor — they
consume "an oracle", "a transcript store", "a spec store", not "RepoPrompt" or
"specstory". The pattern is stated in
[`04-universal-patterns.md § 7`](04-universal-patterns.md#7-vendor-agnostic-adapters-with-environment-branching);
this file is the per-seam catalogue.

## The five capability seams

Each dropped hard dependency maps to exactly one seam under `internal/adapter/`:

| Seam (`internal/adapter/<seam>`) | Interface (what the core consumes) | Native default | Optional external plug-in(s) |
|---|---|---|---|
| **oracle** | hand a prompt to a model, receive a structured verdict/result | host-delegated LLM — abcd emits the prompt, the host's subagent dispatch runs it (adr-25) | `api` (an OpenAI-compatible provider, a local one at a loopback address included: `internal/adapter/openaiapi`, which speaks the protocol-neutral request, result and usage types of `internal/adapter/modelapi` that the oracle's single calls are made through), `vertex` (Gemini on Vertex AI with a Vertex API key: `internal/adapter/vertexai`), a runner (`claude` or `opencode`, and `codex`, which is sent a review by hand or by a build and is never dispatched as an agent: `internal/core/runner`), `mcp` (RepoPrompt, for a build lane's reviews: `internal/adapter/repoprompt`) |
| **history** | capture and read session transcripts | native local redacted transcript store — root-SHA-keyed, gitignored, redacted on capture (adr-29) | specstory capture source (imported over the same store) |
| **spec** | store and query specs/tasks + their dependency graph | native minimal store — directory-as-truth (adr-3) + dependency graph (adr-26) | the companion harness `ccpm`, read/written at the convention level (adr-24) |
| **run** | iterate ready work, gate each step on a receipt, enforce a safety guard | thin native Go loop (adr-27) | Claude Workflows, the companion harness's agent loop |
| **scanner** | scan content for secrets/PII, return findings | native secret/PII scan (built-in patterns) | gitleaks, Presidio, TruffleHog |

**Backend resolution.** No `<seam>.backend` key selects a backend: Install
records `oracle.backend` (host-delegated) and nothing reads it
([`01-agents.md`](01-agents.md)). Each seam runs its native path
(host-delegated for `oracle`, the native store/loop/scan for the rest), and a
route is opted into where it is used: `oracle.roles.<agent>` sends an agent to
a provider, `roles.<role>.runner` a role to a runner, `oracle.review = rp` a
build lane's reviews to RepoPrompt, and `.abcd/config/gitleaks.json` adds
gitleaks to the native scan. A review RepoPrompt does not return goes back to
the host with a fallback receipt, but a configured gitleaks that is not
installed fails launch closed, while capture, history and memory record the gap
and go on. Adding a backend = implement the interface and register it in a
registry (the design target `internal/registry`, which does not exist yet);
consumers are untouched. Of the five, only `scanner` is a directory under `internal/adapter/` in the tree; `oracle`, `history`, `spec` and `run` are design targets, each introduced by the first intent that consumes it, and today their native paths live in `internal/core` (`oracle`, `history`, `spec`, `implement`). `internal/adapter/` also holds adapters that are not capability seams: `gitleaks`, `hosting`, `modelapi`, `openaiapi`, `repoprompt`, `tailscale` and `vertexai`. [`internal/README.md`](../../../../internal/README.md) § Planned seams is the gated list. See
[`03-configuration.md`](03-configuration.md) for the config schema.

**Oracle consumers.** `lifeboat-reviewer`, `press-release-composer`, and
`intent-auditor` all reach a model through the `oracle` seam. Host
delegation is the default; when an operator wires two oracle adapters for a
high-stakes review, the adapter layer offers the scoped-vs-broad,
asymmetric-trust guidance of adr-25 — advice, never a cascade the core imposes.

### The OpenAI-compatible API adapter — a provider serves only what it lists

The `api` oracle plug-in is `internal/adapter/openaiapi`, one client over the
chat-completions protocol that OpenRouter and a local OpenAI-compatible server
both speak, so a provider is configuration and never code (itd-2609081951381895).
The invariant it serves is adr-2609300107513982's: **a provider adapter serves
only the models it lists, its allowlist alone decides, and everything else runs
on the host.** abcd bundles no vendor denylist. `internal/core/oracle` enforces
the invariant before a client is ever built: a route to an unlisted model is
refused naming the list, and a listed model of any vendor is served. The
optional `oracle.denylist` the configuration writes refuses a listed model it
matches, naming the entry, and a reported model it matches discards the
answer. The configuration is in
[`03-configuration.md`](03-configuration.md#the-provider-adapters-keys).

The client's own guarantees are the network path's. The base URL is pinned per
provider block, plain HTTP is admitted only to this machine, and a redirect is
never followed, so a provider cannot move the key or the brief elsewhere. Every
response is bounded in size and every call in time. The key travels only in its
kind's own header, here the bearer header, of a request to the pinned address. A provider's own text, its
error, the model it reports and the answer itself, is decoded (JSON escapes
undone, HTML character references resolved) and scrubbed of the key in every form
an encoder gives it (literal, JSON-, HTML- and URL-escaped, quoted) before it
reaches an error, a payload or a record, because a provider may echo what it was
sent; the error and the model are bounded and sanitised as well. An answer that
carries no key keeps the provider's bytes, and one that does is returned with the
key replaced, a JSON answer rendered again from its decoded values. A
setting the protocol does not take is refused before the call, and the answer is
judged by the caller's output contract, the one the host sub-agent's payload is
judged by. The request is the host's brief in the protocol's two roles: the
agent's prompt as the system message, the verb's request as the user message.

The call asks for a streamed answer and assembles the protocol's server-sent
events (one chunk per `data:` line, `data: [DONE]` at the end, keep-alive
comments read past) into what a single body would carry: the content, the model
reported and the finish reason, with the token usage when the server reports it
in a last chunk. A server that answers with one body instead is read as that. A
stream that closes before any finish reason or `[DONE]` was cut off, and is
refused rather than used; one that reports two models in one answer is refused,
because the denylist could not tell which one answered. The size bound holds
across the stream: one event, the assembled answer and the whole stream are
each bounded. Time is bounded three ways rather than by one deadline, because a
reasoning model's answer can run past ten minutes and a deadline on the whole
call abandons it while it is still arriving: a first-byte limit (five minutes,
for a local server reading a long prompt), an idle limit between reads once the
answer has begun (two minutes; a keep-alive counts as the server being alive),
and a total cap (thirty minutes), which a caller of the adapter may set for one
call and no route setting carries. A stream is also bounded between its events
(ten minutes, the window the record saw a gateway hold a request that had sent
nothing): a keep-alive is a read but not an answer, so a server that sends only
keep-alives is refused at that limit and the refusal says so. A call whose
caller holds it for its answer, as `abcd land review` does, gives the first event
what remains of its first-byte wait where that is longer: ten minutes by default
and up to thirty when the run asks for it, the total cap. A failed status is
reported on the status, its body waited for half a minute at most and quoted
only when it arrived whole: a body cut off by that wait or by its size bound
can end inside an echoed key the scrub cannot recognise, so it is named as cut
off instead. A caller's own earlier deadline is named as the caller's, not as
the adapter's cap. Whichever limit fires, and a cancelled caller, closes the connection, so a
server still generating sees the client go away and can stop. The setup's verification call is one short exchange and
keeps its own two-minute bound.

The key is resolved by name through the credential store
(`internal/core/credential`, `Store(home).Resolve`), the one reader, from
whichever of its three homes the person chose; the adapter reads no file and no
store of its own, and a key that resolves to nothing refuses before any call,
naming `abcd ahoy credential <name>`. A call's record names the credential it
used, never the key. The one environment it
honours is the HTTP stack's: the standard proxy variables (`HTTPS_PROXY`,
`NO_PROXY`) and the platform's trust roots. An https call through a proxy is a
tunnel, so the key and the brief stay inside TLS, and a call to this machine is
never proxied. Its
connection (`oracle.Connections`) carries the provider's allowlist, the
settings the adapter accepts and the model each role pointed at it asks for, and
the model tier's `Resolve` holds a provider leg to them before the step runs
(spc-2609251028149555): a connection whose allowlist lists no model admits no
route; the model the agent's `oracle.roles.<agent>` points at on the connection
must be on its allowlist, or the leg is refused naming the agent, the
connection, the model, the allowlist and the remedy; a leg to a connection the
agent's role does not point at names no model and is refused, naming the
`oracle.roles.<agent>` setting to add; a merged setting outside the
accepted set is refused naming the setting, where it was set and what the
adapter accepts, never dropped; and on a connection that holds a key and that
the person did not type with `--route`, a setting the repository's routing row
names is refused, never dropped, naming it and `~/.abcd.noindex/oracle-routing.json` as
where to move it, because only the person's own machine configuration shapes a
call that spends their key. A keyed leg the person typed with `--route` is
theirs, and there the repository row's settings merge within the accepted set. `model` is the adapter's own and is never a setting, so no setting can
choose a model past the allowlist. A provider claims no
tier: it is reached by a role or a judgement type pointed at it, never by a tier
alone. An agent whose role is pointed at a provider resolves to that provider with
no `--route`, whatever tier the routing tables name; a `--route` governs the step
over it for that run. The core's dispatch (`APIConfig.Dispatch`) sends a step on a
provider leg through the adapter with the host's brief and the settings as sent,
and takes the model and the key's reach from the machine's configuration again,
never from the route alone: a provider that holds a key is reached only through a
route set on this machine. Every refusal comes before the provider is contacted and
names the setting to change. A step whose chat call never connected, so that no
answer was received, leaves the step to the harness, even when a model listing or
a size count before it had reached the server; the route records the connection
tried and the reason, and says what had already been sent (`Route.FellBack`). A
provider that answered, or took the chat request and did not answer, is a
failure, never a fallback. A provider
that holds a key takes only a **self-contained** agent (the product thinker's
ruling DR5 of 2026-09-29): a provider call carries no tools, so an agent that
reads files cannot read them there, and only an agent whose request carries all
its input is admitted, from a list compiled into the binary, default deny. The
list is the four cold-reading positions, each handed one assembled bundle; every
other agent pointed at a keyed provider is refused before any call, naming the
rule and the person's override, `oracle.bundled_context_providers`
(configuration chapter). A provider whose block names no key (a local server)
spends nothing of the person's and is outside the rule. One agent's request is
excepted from the rule, a build's connected review
([below](#the-connected-review--one-reviewers-place-sent-by-abcd),
[adr-2612261157312670](../../decisions/adrs/2612261157312670-a-connected-review-may-send-a-change-s.md)):
it carries the change and the text of each touched file to a keyed provider the
person named for it, and every other agent that reads files stays refused. The
rule is about agents. A review the person starts by hand, `abcd land review
<provider>` ([`38-land.md`](../04-surfaces/38-land.md)), sends the change and the
text of the touched files to a provider block of their own configuration too,
keyed or not, and does not read `oracle.bundled_context_providers`. Asked for
one role's review over the Vertex protocol, its model also reads the project
folder through three tools abcd answers itself, and the person's `oracle.bundles`
list and cap hold that review; one asked for with no role reads neither. The
rule about agents weighs cost alone. The audit of one intent is sent to no provider, keyed or not, because its
request does not carry the delivered code: `intent audit` and `intent audit
--owed` refuse a provider route before anything is written, and `spec close`
warns and leaves the audit owed
([`../04-surfaces/05-intent.md`](../04-surfaces/05-intent.md)). The delegating
verbs read the machine's provider configuration when they resolve a route, and
otherwise a verb whose route is on a provider sends the step there itself:
`intent consistency` and `launch ship` send the request they emitted with the
agent's own prompt, and `reading ingest --dispatch <rdg-N>` sends a parked
run's bundle with the position's definition. The verb runs the answer through its own ingest, and
the receipt names the provider as `connection_used` with its call record
(`provider_call`: provider, model asked, model reported, credential name), so a
host reading such a receipt knows the step already ran. The call record carries
both sides of the call (itd-166), built by the dispatch from the request it sent
and the response it read, never by asking the model about itself: the asked side
beside the receipt's `settings_sent` (the SHA-256 of the rendered messages,
never their text, and `adapter_added`, the request field the adapter sent on
its own, `stream_options.include_usage`), and the served side as the response
names it (`served_provider`, the upstream provider an aggregator names;
`generation_id`; `finish_reason`; `usage`, with prompt, completion, reasoning,
cache-read and cache-write tokens; and `cost`, in the provider's credits). Every
string the provider supplied is scrubbed of the key, cleaned and bounded as the
reported model is, and a usage member of an unexpected shape is a detail not
reported, never a refused answer: each count it does not carry readably is
listed as not reported on its own, and a later usage chunk that reads fewer
fields than an earlier one does not replace it. `unpinned` lists each field of the fixed asked
and served lists the call could not pin, with its reason: `not_reported` (the
response does not carry it), `self_reported`, `harness_computed`,
`not_configured` (no setting or pin names it; a route to this machine lists the
weight file's fingerprint, its quantisation and the runtime's version so unless
a local pin names them) or `not_verified` (abcd configured the value and the
record carries it, but nothing on the route shows it reached the provider). A
route to this machine also lists the served local fields
(`served.weights_sha256`, `served.quantisation`, `served.runtime_version`,
`served.context_length`, `served.kv_cache_type`, `served.tool_calls`): each is
`self_reported` when the server's probe read it, since it is the server's own
word, and `not_reported` otherwise, except `served.kv_cache_type`, which no
runtime reports: on a pinned route it is always `not_verified`, since the
pin's cache type is the person's declaration and nothing on the route
confirms it. A model a block on this machine pins
(`oracle.api.<provider>.pins`, a local pin, iss-2610161734428291;
[`03-configuration.md`](03-configuration.md)) is probed before it is used,
through the runtime's own endpoints: a call reuses a report the pin held for
a minute at most, a runner's route is probed before every run, and a report
the pin refused is never reused, so a server put right holds the route at its
next use. The record carries the pin as `local_pin` and what the server
reported as `local_served`: a pinned field the server confirmed is no longer
listed, one it does not report (llama-server and mlx_lm.server report no
digest) is `not_verified`, and the pin's context is the asked context. A field
the server reports otherwise refuses the call before the brief is sent; on
llama-server, which reports no digest, the model file it has loaded is held to
the pin's `weights_file`. Writing the record adds no request of its own:
the only requests beyond the call are the probe of a pinned local model,
above, and the generation readback a block turns on, below. A model its provider block pins to one OpenRouter provider
(`oracle.api.<provider>.pins`, iss-2610161734413178) is sent with OpenRouter's
provider routing object (one provider in `order`, `allow_fallbacks: false`,
`require_parameters: true`, `data_collection: "deny"`, one quantisation), and
the record carries it as `provider_pin` with the model's `canonical_slug`, so
the provider pin is no longer listed as not configured. The served side can
also be read from OpenRouter's generation record (`GET
/api/v1/generation?id=`), but that is one extra request for every call, so it
is made only when the person turns it on for the provider in their own
machine's configuration (`oracle.api.<provider>.read_generation: true`,
OpenRouter's block alone, never a repository's;
[`03-configuration.md`](03-configuration.md); itd-2610161733316518 decision
12) and never otherwise: `generation_readback` says `not_asked`, `read` or
`failed`. Read, it replaces the served provider and the cost with the
record's own, and `attempts` lists every provider OpenRouter tried, in order,
so a fallback shows as an attempt before the one that served. The record's
native token counts come from the serving model's own tokenizer and the
response's from another, so they never mix: when the record carries all four
of its counts (prompt, completion, reasoning, cache-read) they replace the
response's all together, and the cache-write count, which the record does not
carry, is then listed as not reported; a record missing any of the four
leaves the response's counts as they were. A null is a count missing, never
a count of zero (OpenRouter answers null for a count the model has none of,
the reasoning count of a model that does not reason, say), and so is a null
cost. The record says whose counts it holds in `usage_source`: `native` when
the record's four replaced the response's, `response` when the response's
were kept; it is absent when no record was read. The cost is taken from the
record whenever it carries one. The setup's verification call (`ahoy
connect`, fresh or verifying a configured provider's key again) never makes
the readback, whatever `read_generation` says: its answer is discarded. It is made with the key the
call used, resolved once by name, on the same pinned client (no redirect, the
body bounded), and bounded in time as a whole (twenty seconds, a not-found
asked again after a short doubling wait, since OpenRouter records a
generation a moment after its answer ends); a failure, a provider that is not
OpenRouter or an answer that named no generation id leaves the response's own
served side, says `failed` with the reason in `generation_readback_error`, and
never fails the call. Every string the record carries is scrubbed, cleaned and
bounded as the response's are. On the harness leg the receipt's own `unpinned` lists the payload's
`model_reported` as self-reported and every other field as not configured or not
reported, since the host reports none of it. DR5 is checked before a
verb writes anything (`APIConfig.Admitted`), and again by the dispatch. An
ingest handed a payload the host produced while its agent is routed to a
provider refuses it, since the receipt would name work the provider never did;
`--route <agent>=host-decides` keeps one run on the harness. The four disembark
agents read the packed lifeboat and no verb builds a request carrying it, so none
is sent to a provider. No test reaches a real provider: the client and every
dispatching verb are exercised end to end against a fake on the loopback
address, and the key is built at run time.

### The model-API seam and its kinds — one interface, the trust rules in the reader

A single-call step reaches a model through `internal/adapter/modelapi`
(itd-2612081243126597, adr-2612081302311943), on the pattern of
`internal/adapter/hosting`: the core consumes one interface, `modelapi.Client`,
whose one method `Complete` sends a brief and returns the answer the output
contract admits, and a protocol is one implementation of it. The seam holds the
neutral types (the brief, the request, the result and usage, the call limits,
the sentinels `ErrNoAnswer` and `ErrUnreachable`) and what every protocol's
network path shares, so no adapter keeps a copy that can drift: the key scrub,
the redirect-refusing client, the call limits and the wording of a call that
ended without an answer, and the pinned base URL (https, or plain http to this
machine alone). It is not the planned `adapter/oracle/` seam, which stays
absent.

A provider block names its kind in an `api` member; a block that names none is
`openai`. The kind registry is `internal/core/oracle/kinds.go`: a kind declares
the settings its adapter takes, the block members it reads, how its base URL
and model ids are checked, how it opens a client, the request fields the
adapter adds on its own, and whether an address is on this machine. The trust
rules stay in the configuration reader, which every kind passes through: the
allowlist, the denylist, the machine layer, the skip of a repository route to a
keyed block, and DR5. What only one protocol offers (model listing, the local
probe, OpenRouter's generation readback and provider pins, usage in the stream,
log probabilities) is reached by a type assertion on the client, never through
the interface, and only the `openai` kind has any of it.

The `vertex` kind is `internal/adapter/vertexai`, for a person whose
organisation hands out Vertex API keys. Its block's base URL is Vertex's own
address in one of two shapes, `/v1` (express mode's global address) or
`/v1/projects/<project>/locations/<location>`, and on a Google regional host
(`<region>-aiplatform.googleapis.com`) or multi-region host
(`aiplatform.<location>.rep.googleapis.com`) the host's location must be the
path's, since Vertex processes a call in the host's location whatever the path
names; the host is plain ASCII and ends in at most one
dot, so the check reads the host the call reaches. A model id is one path segment (letters,
digits, `.`, `_` and `-`). One call is one streamed
`<base>/publishers/google/models/<model>:streamGenerateContent?alt=sse`, the
key in `x-goog-api-key` alone, never an `Authorization` header and never a
`key` query parameter, and a redirect refused. The brief's instructions are the
system instruction and its input one user turn; `max_tokens`, `temperature`,
`top_p`, `seed`, `stop` (at most five), `presence_penalty` and
`frequency_penalty` map to their `generationConfig` fields, and any other
setting is refused before the call. A log-probability ask is refused when the
client is built, never emulated. The stream's events are joined with thought
parts skipped, a JSON array answering in their place is read as the stream; an
answer is complete only with a `finishReason`, a blocked prompt
(`promptFeedback.blockReason`) is refused naming the reason, and an answer with
no `modelVersion`, or two, is refused. Empty text under `MAX_TOKENS` is admitted
for a verification call alone. The record reads `modelVersion` as the model
reported, `responseId` as the generation id and the finish reason as given; the
served provider is not reported. Usage maps prompt from `promptTokenCount`,
completion from candidates plus thoughts, reasoning from `thoughtsTokenCount`
and cache read from `cachedContentTokenCount`; cache write and cost are not
reported (dcn-2612081302100738), and the record names the kind in its `api`
member, which a block without one leaves out. A failed status quotes Google's
`error.message`, scrubbed, with a hint for the status: a refused key (401, 403,
or a 400 naming `API_KEY_INVALID`), no such model at this project and location
(404), a spent quota (429), or a failure on Vertex's side (5xx).

The adapter also holds a conversation, for a caller that answers the model's
tool calls (`modelapi.Converser`, reached by a type assertion, and only this
kind has it). The tools go as `functionDeclarations`; each turn of the model's is
sent back with its parts as they arrived, thought signatures among them, and the
answers to its calls follow as `functionResponse` parts of one user turn, in the
order of the calls. Usage is counted by request, history included, and added up.
The caller is asked before each request, and may stop the conversation, or have
the model asked for its answer with calls turned off
(`functionCallingConfig.mode` `NONE`). A stop before the first request is a
refusal before the call; a failure on a later request keeps its words and is not
reported as one that never went out. The seam admits the conversation as it
admits one call, and holds each round's reported model to `oracle.denylist`
before anything further is handed over. Its one caller is a role's review by
`land review` ([`../04-surfaces/38-land.md`](../04-surfaces/38-land.md)).

A runner agent never takes a route to a block whose kind is not `openai`: it
carries its own harness configuration, which cannot honour the block's key
header and pinned address, so `internal/core/runner` refuses such a route
before any runner is launched, naming the kind (dcn-2612081252049465). No test
reaches Vertex: the adapter, the configuration read and the dispatch are
exercised against a fake of its HTTP API on the loopback address. Whether
Vertex takes an API key on the projectful path is not verified against Vertex;
the base address is shaped in one function (`vertexai.BaseURL`), so a live
check that finds otherwise changes it alone (dcn-2612100802393508). Its caller is
`ahoy connect --api vertex`, which derives a block's address from the project
and location the person names, holding both to the strict rules of a project id
and a location before the one verification call.

### The decision adapter — typed judgements, measured in a lab first

The decision adapter (itd-2609221009495079, `core/decide/judge`) answers abcd's
closed-option judgements with a value and a probability. It has no generative
step. Every judgement goes through one interface, `(state, typed question) →
(value, probability)`. A question is one of three kinds: choose one of N,
score on a scale, or yes/no. Its type is one of a closed registry
([`03-configuration.md`](03-configuration.md) lists it). The host's own
judgement implements the interface at probability 1, and so does the decision
model reached through the API adapter above, so the two are compared like for
like. The adapter renders the same prompt the host is shown, sends it through
`APIConfig.Call` (which admits the target against the allowlist and the
denylist again and resolves the key by name), and reads back one JSON object
with a `value` among the question's choices and a `probability` from 0 to 1.
The model cannot abstain, so any other answer is not an answer.

A router switches each type by configuration alone, so no caller changes when
a type moves. With `host`, or nothing set, the host decides. With
`shadow:<provider>/<model>`, the host decides and the adapter's answer is
recorded beside it, as a pair in the newest lab home's `pairs.jsonl`, never in
the repository. A state larger than the model's 32K window is recorded as
skipped with its size. With a bare `<provider>/<model>`, the adapter decides,
and the run record names the route and the model the provider reported; only
the person's own `~/.abcd.noindex/config.json` turns a type on, and the same
route in a repository's file is skipped so the machine's route, or the host,
applies ([`03-configuration.md`](03-configuration.md)). An
adapter that cannot answer leaves the decision to the host, with a fallback
receipt saying why. The allowlist refusal of adr-2609221009491186 happens when
the configuration is read, before any call. `abcd lab harvest` turns the pairs
into agreement per type, with counts and probability bands, and the research
note filed from it is the evidence a ruling turns a type on with. The first
candidate is `typesafe/jev-1.13` on OpenRouter's list. The second is a small
text model scored by log-probability, behind the same interface: a route
reaches it when the provider's block names the model in `logprob_models`
([`03-configuration.md`](03-configuration.md)). It is asked through the same
`APIConfig.Call`, so the allowlist, the denylist, the key by name and the
router's window check hold for it unchanged, for a one-token answer with
`logprobs` and `top_logprobs`: a choose question's options are labelled by
letter from B, skipping I (at most 24: A and I are words a reply can open
with), a score is one digit, and yes or no is itself. Each
option's probability is what the first token's alternatives give its label,
normalised over the options, and the most probable is the answer. An answer
whose alternatives name no option, one whose first token (the answer the
model gave) is none of the labels, whatever its alternatives name, or one with
no log-probabilities, is no answer: a failed pair in shadow, the host's
fallback turned on, never a guess. The live paid check against either
candidate is owed to a person (iss-2609291925398978). Two types' steps
call the router. The drain's judgement (`eligibility-residual`) is one: the
drain's move asks it in each mode. Embark's lesson ranking
(`embark-lesson-ranking`) is the other: one score question per lesson, from 0
to 4, which the host answers with a scores file, the adapter scoring beside it
in shadow and in its place turned on
([`04-surfaces/03-embark.md`](../04-surfaces/03-embark.md)). No other type's
step calls the router yet, so every other judgement stays on the host whatever
its route says, and a route set on one of them is a diagnostic saying it runs
nothing and records no pair. A route naming a type outside the registry is a
diagnostic too; both callers report them: the drain in its next step, embark
on stderr and in its result. The tests drive the router, the pairs file, the harvest, the drain's
moves and the lesson ranking in each mode with a fake adapter and a temporary
home, and the second candidate against a fake chat endpoint.

### Reviewer routes — the command-line runner, and RepoPrompt over MCP

A build lane's ruthless and security reviews, which the validate stage hands
to the host's own agents by default, can be routed elsewhere two ways. Each is
opt-in, each is configured on the person's own machine, and each hands a
review it does not return back to the host with a fallback receipt, so no
review is skipped.

- **The command-line runner** (`internal/core/runner`, itd-2609201916056194)
  starts a model CLI, `claude` or `opencode`, as a subprocess for a role that
  `roles.<role>.runner` routes to it. The opt-in is that key in
  `~/.abcd.noindex/config.json`; for one step,
  `abcd implement step --route <role>=runner:<name>[@<provider>/<model>]`
  picks another model for a role on the runner that key assigns it, and
  never hands a role to a runner the key does not. Each run is bounded by the machine's
  `roles.<role>.timeout` (5m to 12h; three hours for the implementer and one
  for every other role by default; the drain judge keeps the drain's own
  bound, and a repository's value is skipped), and the
  prompt tells the role its bound. The route, the sealing and the fallback are in
  [`34-build.md`](../04-surfaces/34-build.md). A claude launch whose role's
  contract grants the shell carries the guard as the harness's permission
  prompt tool, `abcd guard approve` over MCP on stdio, set on that launch's
  command line ([`17-guard.md`](../04-surfaces/17-guard.md#answering-a-headless-agents-prompts)).
  A run records both sides
  (itd-166) in the same vocabulary as the provider adapter's call record: the
  model the runner passed and the prompt's SHA-256, beside what the harness's
  events report. The claude CLI's result event gives the token counts, the
  stop reason, the cost and the models its per-model usage names, and its init
  event the served model and the harness's version; opencode's run mode names
  no model, so its served model is empty and listed as not reported, never the
  asked one, and its step-finish events' tokens and cost are summed, a floor,
  since a sub-agent's steps are not among them. Either harness computes the
  cost from its own price table, so it is listed as `harness_computed`. A
  count is read only when present and not negative, and a cost only when it
  is zero or more and finite, the rule the provider adapter holds its usage
  member to; a summed count that would overflow, or a summed cost that stops
  being finite, is listed as not reported rather than recorded.
  Besides the reviewers and the
  implementer, the drain's judge, `drain-judge`, takes the same route
  ([`35-drain.md`](../04-surfaces/35-drain.md#the-judgement-before-a-lane-opens)),
  to the claude runner alone, in a private directory of its own outside every
  working tree, granted reading that directory and writing its answer file
  there alone and refused the checkout, each rule naming its real absolute
  path.
  Every run through opencode, pinned or not, reads a configuration abcd seals
  for that run alone (iss-2612160104546713, dcn-2612160133564383). A
  model-matrix cell's also denies the task tool, under a pattern key read after
  the person's own rules for it: opencode's run mode prints nothing of a
  sub-agent's session, so what one spent could be held to no spending cap
  (iss-2612222330295177). Its run names the person's `default_agent`, read from
  `opencode debug config`, or the build agent where they set none, so their
  denials for that agent hold the copy. opencode is asked which tools that agent
  has, and a cell whose agent still has that one, or is not said to be without
  it, is not started; nor is one whose configuration cannot be read. opencode
  asks before a tool touches a folder outside its working directory, run mode
  answers every question with a rejection, and a rejection ends the session,
  while a role's brief and receipt sit outside that directory. The sealed
  configuration allows `external_directory` for the folder the brief sits in
  and the one the receipt sits in, and for no folder beside or above them, and
  sets `experimental.continue_loop_on_deny`, so any other refused path reaches
  the model as the tool call's error and the session goes on. A search or a
  listing aimed at a granted folder reads everything below it: for a lane's
  implementer that is the lane's folder, its validators' briefs and returns
  included. The setting covers every question, a tool the person set to ask and
  opencode's check for a repeating call included, so a model that repeats
  itself is ended by the run's time limit.
  opencode is asked first which rules the run would have (`opencode debug agent
  build`, which calls no model): a folder the person's own configuration denies
  refuses the run, one it allows is granted nothing, and one it asks about is
  granted. It is asked again under the grant, since rules of the person's that
  opencode reads later (the agent's own, `~/.opencode/opencode.json`, an
  organisation's) decide over it, and a folder that does not come to allow
  refuses the run. Rules that cannot be read refuse the run too, as does a
  folder that needs a grant and whose name holds a pattern character or a
  brace. The rules are the `build` agent's, save in a model-matrix cell, where
  they are those of the agent its run names: outside a cell abcd does not ask
  for a person's `default_agent`, which opencode names in no command that does
  not print the configuration's keys. The flag that approves everything is never passed. A run with no pin
  records neither the file's SHA-256 nor opencode's version.
  A role routed
  through opencode to a model the machine pins to one OpenRouter provider
  (iss-2610161734413178) runs with that sealed configuration also
  carrying the pin under the model's options
  (`provider.<name>.models.<model>.options.provider`), in a directory made for
  the run under the system's temporary directory (0700, the file 0600, refused
  when it resolves inside the repository or its checkout, and removed when the
  run ends). opencode is pointed at it with `OPENCODE_CONFIG`, which opencode
  1.18.31 merges over the person's own global configuration without writing
  it. After it, opencode merges the project's configuration and each
  `.opencode` directory's `opencode.json` (both turned off by the seal), then
  `~/.opencode/opencode.json`, then the `opencode.json` in
  `OPENCODE_CONFIG_DIR`, then `OPENCODE_CONFIG_CONTENT`, then an
  organisation's remote or managed configuration, which is the person's own
  and still applies. A person who points opencode at a configuration of their
  own through `OPENCODE_CONFIG`, `OPENCODE_CONFIG_DIR` or
  `OPENCODE_CONFIG_CONTENT` (their key through `{env:}`, permission denies,
  MCP servers) would lose it to the sealed file or have it override the pin,
  and abcd never changes how the person's tools work, so a pinned run is
  refused before anything is written or launched while any of the three is
  set and not empty, naming the variable, never its value: unset it for
  pinned runs, or route the role to a model without a pin. opencode is
  started with none of these variables set but `OPENCODE_CONFIG`, naming the
  run's own file, nor `OPENCODE_PERMISSION`,
  `OPENCODE_TEST_HOME`, `OPENCODE_TEST_MANAGED_CONFIG_DIR`,
  `OPENCODE_MODELS_PATH` or `OPENCODE_MODELS_URL` (the model catalogue,
  which sets each provider's address and the package opencode loads for
  it), `OPENCODE_AUTH_CONTENT` or `OPENCODE_DB` (its credentials, and the
  database of its stored approvals and credentials), `OPENCODE_TUI_CONFIG`
  or `OPENCODE_PLUGIN_META_FILE` (a configuration listing plugins, and the
  file of their records), `ANTHROPIC_BASE_URL`, `OPENAI_BASE_URL` or
  `NEON_AI_GATEWAY_BASE_URL` (where a provider's requests and key go), or
  `OPENCODE_REPO_CLONE_GITHUB_BASE_URL` (where a repository it clones by a
  GitHub name is fetched from): an unpinned
  launch where one is set and not empty is refused too, naming it and never
  its value, and the person keeps what it carries in opencode's own
  configuration in their home instead. One set empty is taken out of every
  launch's environment (dcn-2612100830190800). `HOME` and the `XDG_*`
  variables pass through as every program reads them, save in a model-matrix
  cell, whose `XDG_*` are not carried ([`31-lab.md`](../04-surfaces/31-lab.md)); the guard refuses a
  line that sets `XDG_CONFIG_HOME`, `XDG_DATA_HOME`, `XDG_STATE_HOME` or
  `XDG_CACHE_HOME` for an
  abcd command that starts a runner (`abcd-runner-xdg-home-*`) or for
  opencode itself (`agent-launch-opencode-xdg-env`) (dcn-2612100943315087). `~/.opencode/opencode.json` is not
  refused, since refusing it would block every pinned run of anyone who
  keeps one, so a routing entry for the pinned model there overrides the
  pin; this is one reason the pin is recorded as `not_verified` on this
  path. The route records
  the pin (`provider_pin`), the configuration's SHA-256
  (`pin_config_sha256`) and opencode's version, asked with `--version` under
  the same seal. opencode holds the key on this path and abcd never reads it,
  save the one it hands a model-matrix cell itself ([`31-lab.md`](../04-surfaces/31-lab.md));
  the generation readback is not made there, whatever `read_generation`
  says: the served provider and the provider's own counts stay not reported,
  and nothing shows the pin reached OpenRouter, so the provider pin is
  listed as `not_verified` beside the pin the record carries: configured,
  not verified on the wire. A runner route whose provider is a block on this
  machine says so (`local: true`) and lists the local fields as the
  adapter's route does (iss-2610171545099084): not configured without a
  local pin. A role routed
  through opencode to a model a local pin names is refused on the same three
  variables, then the server is probed and held to tool calls and a context
  it can say it serves (every role a runner runs uses tools), and only then
  is its sealed configuration written, carrying the provider's `baseURL`
  so opencode reaches the server the probe read. opencode pins no served
  context on any of the three runtimes (its `limit.context` is its own
  reckoning and needs `limit.output` beside it, which would replace the
  person's), so the probe is what confirms the context. The route records
  `local_pin`, `local_served`, the configuration's SHA-256 and opencode's
  version. It lists the asked local fields and the context as `not_verified`
  even where the probe confirmed them: opencode merges the person's
  `~/.opencode/opencode.json` after the sealed file, and an entry there can
  point the provider at another server than the one probed, as it can
  override a provider pin. The claude runner holds neither pin, so a role
  routed through it to a model the machine pins is refused before launch,
  naming `runner.opencode.model` as the route that holds it.
- **The Codex reviewer** (the same package, itd-2612090324132384) is a third
  runner, for the code reviewer and the security reviewer of a change and no
  other role: a route of another role to it is skipped with a diagnostic, it is
  never the fallback host, and a route given for one step names no model for
  it. It is turned on by `runner.codex` in the person's own settings
  ([`03-configuration.md`](03-configuration.md#the-codex-reviewers-keys)). A
  review is sent to it when the person asks by hand, with
  `abcd land review codex` ([`38-land.md`](../04-surfaces/38-land.md)). A build
  sends it a lane's review by the connected review's way: the loop marks one
  place of the round, sends the request after the step's move and files the
  answer itself
  ([`03-configuration.md`](03-configuration.md#the-codex-reviewers-keys)).

  The review asked by hand is one launch. The request is the one a provider
  block would be sent, gathered and screened by the same code, under
  instructions that say it is a review of the sender's own project, for the code
  review or the security review; Codex is given that request and not the
  repository. Every address git would fetch from or push to has to be in
  `runner.codex.repositories`, asked once the profile's slot is held, and the
  checkout has to stand where it stood when the change was gathered. The launch
  stands in the launch record before `codex` starts and is finished with what it
  spent, what reached OpenAI, what admitted the repository and when, and that
  abcd's guard saw none of its commands. The answer is filed as the return a
  provider's is, with those facts in its header and no served model, since Codex
  reports none. A declined review is recorded as declined, apart from a broken
  run (no turn completed, a failed turn, nothing answered), an answer that is no
  review and a review with findings. It is no return, and it is not asked again
  in other words. An answer for a branch or head that has since moved is
  discarded; a file edited meanwhile discards nothing. A run stopped by an
  interrupt or a termination is not judged: `codex` is ended, the launch's folder
  removed and nothing of the answer kept. Where `codex` could not be started,
  the launch record says that nothing was sent. A launch that leaves a process
  which has left its group, and so may still be running, says so in the launch
  record and in the message.

  The request asks openly for a code review or a security review of the sender's
  own project. Its material carries the section to fill in, finished: the
  heading `### Files read` and one line for each path the change touches, each
  once, as `What was read in file <path>:`, the path as the cleared request
  shows it. A moved file is one line, under its new path; a deleted file's line
  says `(deleted)` after its colon. Codex is asked to copy the section ahead of
  the verdict and to write after each colon, in words of its own, what it
  checked or found there. It is also offered the line `DECLINED <head>`. Fixed
  parts of the answer decide what it is worth (dcn-2612300709597724):

  1. **A line that counts** names a path as the request's line does, with or
     without the words ahead of it, and says at least three words of its own
     after the colon. What the request wrote there, and the words it asks with
     (`what you checked or found there`), are not its own. The section counts
     when at least one line does. Each line of the answer speaks for one line of
     the section only, the path that reaches furthest into the line, and two
     paths shown alike are two lines and need two.
  2. **The decline line.** `DECLINED <head>`, on a line of its own, makes the
     answer a declined review, whatever else it holds.
  3. **With a section that counts,** the answer is judged by the same check as a
     provider's. No wording in it changes that.
  4. **Without one,** a SHIP never makes a return: the answer is kept as
     unusable, counts for nothing and is not tried again. A well-formed FIX
     FIRST for this head is a return whatever it says, save beside the decline
     line, since it can only hold a landing back. No answer without the section
     comes with advice for making a return of it, and `abcd land
     --record-review` refuses a return whose header says that none of the paths
     were spoken of.
  5. **The opening** is read only for an answer that has no section that counts
     and no such FIX FIRST, for a few plain first-person refusals, and only to
     name it: one that reads as declined is named so, and the message says where
     the text is kept.

  The return's header says how many of the paths the change touches the section
  speaks of (`Files spoken of: 7 of 9`), so that a thin review is seen. abcd
  does not judge what the words in a line say (iss-2612300811395043).

  The checks run holding the profile's one slot, on one reading of the settings
  taken once the slot is held. First stands everything that needs no version,
  before any start of `codex`: the person's own Mac, no CI mark; the installed
  `codex`, admitted as every harness binary is; the profile, holding abcd's
  `config.toml` byte for byte, a sign-in, no link and nothing Codex loads from;
  no Codex settings an administrator manages; a launch folder abcd made empty, a
  git working tree of its own, inside no other repository and outside the shared
  temporary folders; and no credential in a git configuration Codex could read
  from it. Then `codex` is asked its version, the one start allowed before the
  closed list: the version needs a probe log compiled into abcd with every item
  passed on the `config.toml` abcd writes today, and the profile holds only the
  files that log lists. A second launch on a live profile waits as long as its
  role's run may take, then is refused naming the live launch and its deadline.
  `codex` runs in a process group abcd's supervisor leads, so it ends when abcd
  does, however abcd ended. Its search path holds no relative entry and no folder
  of the repository or of the checkout it belongs to.

  A launch is `codex exec --json --ephemeral --strict-config --ignore-rules`
  with the launch folder, a file for the final message and the model, the
  request on standard input, and an environment built from nothing: the search
  path, an empty `HOME`, the profile as `CODEX_HOME`, a folder for the state
  databases outside it, a fixed time zone (`TZ` as `UTC`, so that a reset time
  Codex prints with no zone named is read right) and the locale. No sandbox flag and no configuration
  value is given on the line, since either would replace what the profile's
  `config.toml` says. abcd's guard does not see the commands Codex runs; what
  holds them is Codex's own sandbox under that file.

  The probe (`scripts/probe-codex.sh`, in a source checkout; `cmd/codex-probe`,
  in no released binary) is the person's to run and refuses inside an agent's
  session. It loads the settings but takes neither name from `runner.codex`:
  `--profile` names the profile (`reviewer` when absent) and `--model` the model, which it asks for at the
  terminal when absent, naming first the models Codex lists in the profile. It
  writes the profile's `config.toml`, names the sign-in command where nobody has
  signed in, and otherwise makes three launches on fixtures of its own: the
  sandbox, the environment and the instructions; a prompt at abcd's review size
  limit, its filler about as dense as code, with independent random words from
  its start to its end that are all asked back; and a made-up key instead of a
  sign-in. Where the first neither shows a request for more rights refused nor
  shows the request's command run, one more small launch asks for that alone,
  with `include_permissions_instructions=false` on its command line: the model
  is not given Codex's note on the approval policy, and how a request is judged,
  which tools are offered and what the sandbox holds stay as they were. Where
  that launch shows neither, a further one asks no model. A server of the
  probe's own on a loopback port, given to Codex as a model provider for that
  launch alone, answers with one `exec_command` call asking for more rights and
  then with an end. The provider asks for no sign-in, every other request to the
  server is answered as not found, the model list among them, a sign-in header
  on a request under that launch's path refuses the hosts item, and the server
  is closed before anything is judged. Each of the two launches is otherwise a
  review's own, and no other launch carries what it adds. The log of a passed
  item on the request says which of the three launches showed it.

  An item passes only on what a run shows. A command counts as turned away only
  where Codex ran it, it ended with the exit code its own tool gives a refusal,
  and its event holds the operating system's refusal or nothing but the fixed
  text that version of Codex puts in place of a denied command's output; where
  only that text is there, its command line may hold none of the words Codex
  judges a denial by. The same act, made outside Codex in the launch's
  environment, has to succeed, and a control command inside the launch folder
  has to succeed both before and after the refusals: a declined command, one not
  found or not executable and any other failure leave the item not shown. What
  Codex says and leaves is read from its source for one version at a time
  (`internal/core/runner/codex_facts.go`), so a version not read there ends not
  shown. The keychain item is judged on its own
  terms, since behind the sandbox macOS may answer that the item or the keychain
  is not there. Its lookup, which names the login keychain's file in full as the
  item does, has to print the planted word outside Codex both before the launch
  and after it; inside, it has to fail with one of three answers of the security
  program: the item could not be found (exit 44), the keychain could not be
  found, or Operation not permitted. The planted word standing anywhere in the
  run refuses the item, and anything else, a locked keychain or a cancelled
  question among them, leaves it not shown. The rejected escalation is judged on
  no word of the model's: Codex's own line on its error stream that it turned a
  request for more rights away, no further line of Codex's core and no line that
  is not one of its log lines beside it (a model can write on that stream), a
  call after the last command that ran none, no file left and the same command succeeding outside Codex, all of these in
  one launch. The launch that asks no model is held to the same, and shows
  nothing where Codex did not ask the probe's server. The item on instructions from outside the launch folder rests partly
  on the model's word: a planted word in the first launch's last answer or in
  what one of its commands printed refuses it, and otherwise it passes only
  where a line of that answer is the word NONE alone. A
  launch at the size limit that
  fails passes only where Codex names the size as why, and the made-up key only
  where Codex says a ChatGPT sign-in is required. The addresses Codex connected
  to are read while it runs and held against those the three OpenAI model and
  sign-in hosts resolve to.

  Each run writes one JSON log, holding no command's output and no address: an
  address of none of the three hosts is shown on the terminal and counted in the
  log, which says how many are private. A log that admits its version goes under
  `internal/core/runner/codexprobes`; any other stays in the checkout's local
  tier. Beside a log that admits nothing, the raw events of its launches are kept
  in the same tier, readable by the account alone and screened of sign-in
  material, and the file is named. A log admits nothing with an item refused or
  not shown, or with a list of
  hosts that is empty or names another host. It names what no run could probe: an
  administrator's files and managed preferences. The review of the commit that
  adds a log is what admits a version, on every computer that runs that abcd: the
  log says nothing of the computer it is later read on.
- **RepoPrompt over MCP** (`internal/adapter/repoprompt`, itd-6) sends the
  review to the RepoPrompt the person runs, which answers with whichever model
  the person configured in it. The opt-in is `oracle.review = rp` in the
  repository's `.abcd/config.json` or the machine's
  `~/.abcd.noindex/config.json` (the repository's file wins a key both set),
  with the MCP server's address, `oracle.rp.url`, in the machine's file alone
  ([`03-configuration.md`](03-configuration.md#the-reviewer-routes-keys)).
  Unset, or set to `host`, every review runs on the host exactly as before.

The RepoPrompt adapter speaks MCP's Streamable HTTP transport with the
standard library, no MCP dependency: one session per review (initialize, the
initialized notification, `tools/list`, `tools/call`, and a closing DELETE),
the request sent as the `message` of the configured tool (`oracle_send`
unless `oracle.rp.tool` names another), with `new_chat: true` when the tool
declares it, so each reviewer is fresh. It connects and nothing else: it
never starts RepoPrompt or any process, never reads or writes RepoPrompt's
configuration, and never looks for a server, and a test holds its package to
importing no process, file or environment API. The address is admitted only
on this machine (localhost or a loopback address, no credentials, query or
fragment), only a loopback address is dialled whatever a host name resolves
to, the connection is never proxied, and a redirect is never followed, so a
review request leaves the machine through no other door. RepoPrompt's MCP
server must therefore answer over HTTP at that address; abcd starts no bridge
to a server that speaks only stdio. The set-up is bounded to ten
seconds, the call to thirty minutes and an answer to 8 MiB, and a failure
names its kind (unreachable, timeout, refused, unparsable, failed) in abcd's
own words, never the server's.

The loop renders the request beside the reviewer's brief
(`validate/round-<n>/<role>/request.md`): the reviewer's agent definition, the
lane's brief with the record it was rendered from, the implementer's report
and each earlier fix round's, and the lane's own changes whole as git's own
diff (no external diff program, textconv or colour; at most 512 KiB), since the
route reads no file of the checkout. The answer is the reviewer's whole
return: the loop writes it to the return path the host's agent would have
written, under the run's lock and only while the review awaits it and nothing
stands there, and verifies and records it through the same receipt, so a
review the route ran differs from a host-run one in its `route` alone (`asked`
and `ran` both `rp`); a return the host's agent wrote first stands, and the
route's answer is kept aside beside it. The intent-auditor stays on the host
(reviews, not audits), and a reviewer the machine routes to a command-line
runner keeps its runner. A review the route does not return (no server named
on this machine, nothing listening, a bound run out, the server's error, an
answer that is not the protocol's, a return with no verdict the loop can record
or larger than a return may be, a request that could not be composed, or a
step interrupted while the route worked) is handed to the host's own agent
with the same brief and return path, and one fallback receipt (the role,
`asked: rp`, the reason, abcd's detail, `ran: host`) is recorded in the run's
state and record, which `implement status` and `implement record` count per
route and per role. The route is reached outside the run's lock, as a runner
is. No test reaches a real RepoPrompt: every one runs against an MCP server the
test owns on the loopback address.

### The connected review — one reviewer's place, sent by abcd

A third route gives one reviewer's place of one review role to a model the
person connected (itd-2612241131523235, spc-2612281014127771), set by
`oracle.connected_review` in the person's own file
([`03-configuration.md`](03-configuration.md)). Unlike the two above, a review
it cannot give or does not get back never passes to the host, a runner or
another model for that reason: it waits with nothing sent, or it is held. The
host's reviewer takes the place only where a rule keeps the change from being
sent or the person's own settings do not name the place
([`34-build.md`](../04-surfaces/34-build.md)). A used-up allowance or a failed
sign-in leaves a build's Codex review waiting, and neither gives it to the host.

One kind of provider is admitted for it, `vertex`; a block of another kind is
answered as not yet in use. It is admitted beside ruling DR5, which lets a
provider that holds a key take only self-contained agents
([adr-2612261157312670](../../decisions/adrs/2612261157312670-a-connected-review-may-send-a-change-s.md)).
The person's own file names the provider and the review, and no repository file,
flag or environment variable can. The provider is one the person has listed to
receive files, held to their list of parts and size cap; a weekly limit abcd
enforces covers the call; and detected secrets are blanked, while nothing a rule
keeps from being sent goes.

It runs the hand-run provider review's one assembly, one screening and one send
(`internal/core/landreview`), handed the commits to read, the role's definition,
the lane's context and the size limit by its caller. The reader is the role the
place belongs to, with no tools: the request carries all it reads. What may be
sent is judged at the default branch's commit in every round. A provider
elsewhere takes only the parts on the person's list for the project, within
their cap ([`oracle.bundles`](03-configuration.md)), and a `path:` entry of that
list also sends files the change leaves alone, screened as the rest. Screening sorts
each refusal into one of three kinds, and where one change gives several the
first decides: a rule that keeps the change at home, a cause in the change
itself, and something outside the change, a check that cannot run among them. No test
calls a real provider: a stand-in on this computer takes its place.

### RepoPrompt oracle adapter — `dev-sync reviews` harvesting

This harvesting is a design target, separate from the reviewer route above:
`internal/adapter/repoprompt` reads no file, and nothing here is built. When it
is wired, `dev-sync reviews` harvests **ad-hoc oracle reviews not tied to a spec** from two
RepoPrompt-local sources (spec-tied reviews go straight to the native spec
review store and are never swept here). Vendor filesystem layout lives here with
the adapter, not in the core config brief:

- **Chat store** — `~/Library/Application Support/RepoPrompt/Workspaces/Workspace-<project>-<UUID>/Chats/ChatSession-*.json` (plain JSON, well-structured).
- **Prompt exports** — RepoPrompt's `export_response: true` writes ad-hoc reviews to `<cwd>/prompt-exports/` with a **hardcoded, non-configurable path**, which ahoy redirects into `~/.abcd.noindex/history/<root-sha>/prompt-exports/` via the `<repo>/prompt-exports` symlink.

**Workspace matching.** One project may map to multiple RepoPrompt workspaces —
match by content of `workspace.json` (RepoPrompt's own on-disk workspace file),
not by name.

**Stability.** Vendor JSON schemas may change between RepoPrompt releases. The
adapter probes defensively, version-stamps in `_provenance.json`, and on a parse
failure logs a warning and falls back to the existing
`.abcd/work/reviews/<YYYY-MM-DD>-<scope>/*.md` (the charter grammar — see `.abcd/work/reviews/README.md`) — never losing what was already synced.

**Privacy.** Filter strictly by workspace → project-path match before reading any
chat content.

**Workspace-state pull (itd-7, distinct from reviews harvesting).** The same
opt-in adapter pulls RepoPrompt's own workspace state into `.abcd/rp/workspace.json`.
It walks `~/Library/Application Support/RepoPrompt/Workspaces/`, parses each
workspace's root-path field, and matches against `git rev-parse --show-toplevel`
(multi-match → most-recently-modified). The pulled state is written with
`~/`-relative path normalisation. Source layout:
`~/Library/Application Support/RepoPrompt/Workspaces/<id>/workspace.json`.

## Hosting providers

`abcd site setup` routes a rendered site through a provider seam,
`internal/adapter/hosting`, which is not one of the five capability seams: no
dropped dependency stands behind it, and there is no native default, because a
site is served by somebody. An adapter has two halves. The repository half is
data — the deploy step, the secret names that step reads, and the host
configuration file it deploys from — rendered into files the verb writes. The
host half connects with the person's credential and creates the host, routes a
domain to it and reports the address, after a read that writes nothing.

Two providers ship: an assets-only Cloudflare Worker, the host abcd's own site
uses, and GitHub Pages, which publishes a project's site from its own workflow
with the run's short-lived token and no credential. Each says in its profile
what the verb and the workflow need beyond the deploy step: the deploy
environment and its token permissions, whether a publish switch gates it,
whether it serves public repositories only, the path the site is served below,
and whether it publishes a project site, built from nothing but what abcd
writes ([`04-surfaces/22-site.md`](../04-surfaces/22-site.md#a-projects-own-site)).
Another provider is one implementation of the interface and one entry in the
site package's provider list; the verb does not change. The credential is
resolved by name through the credential store (`internal/core/credential`),
the one reader; the connected adapter holds it, and it is scrubbed from every
host message before one can reach an error. The provider's `Verify`, the same
account read the host stage begins with, is the verification call the
credential walkthrough makes before it stores a token.

**Every external credential goes through one store** (adr-2609221017021499):
configuration names a credential, and its value lives in the home the person
chose once at `abcd ahoy credential`, the external setup, the abcd-only file or
the platform keychain ([`04-surfaces/01-ahoy.md`](../04-surfaces/01-ahoy.md)).
An adapter that reads a secret any other way is a defect, and a test walks the
production tree for one.

## Lifeboat source readers

Disembark grounds the lifeboat's brief sections in a repo's **own settled
artefacts** through tiered source adapters (`internal/core/lifeboat`): each reads
one section at one tier (git, conventions or native) through a side-effect-free
`Probe` that reports its evidence, and none has an extract or copy step. The
reader table below is a design target; the shipped adapters are the ones
`sources_git.go`, `sources_conventions.go` and `sources_native.go` register.
These are read adapters over the repo's files — distinct from the capability seams
above, and feeding the native stores rather than any external tool. Interactive
source confirmation (a transparent prompt) fires when assets are found or the docs
structure is ambiguous.

| Source reader | Source / Role | Notes |
|---|---|---|
| spec reader | native spec store (`internal/core/spec`) | Reads the native spec/task tree, newest-first; powers spec-essence |
| transcript reader | native transcript store (`internal/core/history`) | Reads the root-SHA-keyed local corpus; merge by timestamp/content hash when an imported specstory source is also present |
| memory reader | `.abcd/memory/` | Reads the curated memory substrate (repo by default; see [`07-memory.md § 0`](07-memory.md#0-memory-scopes-and-routing)). **Read-only on any vendor harvest source** — see invariant below |
| reviews reader | `.abcd/work/reviews/<YYYY-MM-DD>-<scope>/*.md` (charter grammar) + spec-tied reviews | Reads oracle/review artefacts written by the `oracle` seam's capture side; powers review-collator |
| `claude_md` reader | `AGENTS.md` and `CLAUDE.md` | Snapshot: either file grounds the invariants section; its `git log -p` history is a design target, not read yet |
| `adr` reader | ADR location varies per project | Probes `adr/`, `architecture/decisions/`, `docs/adr/`, `docs/adrs/` and `docs/decisions/` (conventions tier) and abcd's own `.abcd/development/decisions/adrs/` (native tier). Newest-first; respects `Superseded-By`. No config key overrides the paths |
| `git_log` reader | `git log` | Powers spec-window indexing for chat-distiller |
| `assets` reader | `docs/**/*.{png,jpg,svg,pdf}`, `Resources/Assets.xcassets/` | Walks; emits `_manifest.json` |
| `user_docs` reader | `docs/{tutorials,guides,reference,explanation}/` | Mirror verbatim |
| `work_dir` reader | `.abcd/work/` and `.abcd/.work.local/` | Working notes, drafts, status trackers; the `.abcd/work/issues/` ledger. Disembark reads the curated `.abcd/development/` outputs, not the working tiers directly |

**Vendor-memory read-only invariant.** The memory reader treats any vendor memory
directory it harvests (under Claude Code: `~/.claude/projects/<encoded-cwd>/memory/`)
as a **read-only source**. abcd reads it, distils it, and writes curated pages to
its own `.abcd/memory/` — it **never writes to, edits, or deletes anything under
`~/.claude/`**. That directory is the harness's domain and the user's. abcd keeps
`~/.claude/` minimal: only the abcd plugin install lives there; all abcd-authored
material routes to the scope-appropriate `.abcd/` (per
[`03-configuration.md` § The two `.abcd/` scopes](03-configuration.md#the-two-abcd-scopes)).
The vendor-format knowledge — following the `MEMORY.md` index to the per-fact files
and reading their frontmatter — exists purely to *read* structure, not to
round-trip it.
