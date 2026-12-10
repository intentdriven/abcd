---
id: spc-2612081304326083
slug: a-person-whose-organisation-hands-out
intent: itd-2612081243126597
origin: researcher-authored
production_mode: hand-written
---
# a-person-whose-organisation-hands-out

## Summary

The design record for itd-2612081243126597: abcd calls Gemini on Vertex AI with
a Vertex API key, for its single-call steps (the typed judgements, the drain's
eligibility judgement among them, and the self-contained cold-reading roles),
behind a shared model-API seam so the next protocol is one adapter package and
one registry entry. Scope follows dcn-2612081252049465: runner agents (the
drain's builder and reviewers) are out, and a runner route to a Vertex provider
is refused. Cost is recorded as not reported (dcn-2612081302100738); a
hand-edited https gateway address is allowed as for OpenAI-compatible blocks
(dcn-2612081302171306). The trust rule is adr-2612081302311943 and brief
invariant 29.

### Approach

- **Seam package `internal/adapter/modelapi`**, on the pattern of
  `internal/adapter/hosting` (not `adapter/oracle`, which `internal/README.md`'s
  planned-seams list holds absent). The neutral types move there: `Brief`,
  `Request{Model, Brief, Settings}`, `Result`, `Usage`, `TokenLogprob`,
  `LogprobSink`, `ErrNoAnswer`, `ErrUnreachable`, `ErrBriefCounted`,
  `ReadableCost`, `PromptSHA256`; an `Option func(*CallOptions)` carrying the
  total, first-byte and idle limits, top log probabilities and the sink; and
  `type Client interface { Complete(ctx, Request, contract func([]byte) error) (Result, error) }`.
  `openaiapi` keeps its API through aliases (`type Brief = modelapi.Brief`,
  `var ErrUnreachable = modelapi.ErrUnreachable`), so every existing test
  compiles untouched.
- **Kind registry `internal/core/oracle/kinds.go`**: `kind{Name, Accepts,
  Members, Open(p, key, opts...) (modelapi.Client, error), AdapterAdded(p),
  Local(p)}`; kinds are `openai` and `vertex`. The `openai` entry wraps
  `*openaiapi.Client` in an `openaiChat` adapter. Optional capabilities are
  reached by type assertion, never through the interface, and only `openai` has
  them: model listing, the local probe, OpenRouter's generation readback and
  pins, stream usage and log probabilities. `callRecord`'s `AdapterAdded` comes
  from the kind, not from `AsksStreamUsage` (which answers true for a nil
  client, so a Vertex block would otherwise wrongly claim `stream_options`).
- **Provider block** (machine layer only):
  `"oracle":{"api":{"work-gemini":{"api":"vertex","base_url":"https://aiplatform.googleapis.com/v1/projects/my-proj/locations/global","key":"work-gemini","models":["gemini-2.5-flash"]}}}`.
  No `api` member reads as `openai`. `base_url` passes `ValidateBaseURL`, and a
  `vertex` path must be `/v1` or `/v1/projects/<id>/locations/<loc>`. A model id
  matches `^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$` (it goes into the URL path, and
  is path-escaped besides). The allowlist, the denylist, the AA(b) machine-layer
  rule and DR5 are unchanged. `pins`, `read_generation`, `stream_usage` and
  `logprob_models` are refused on a `vertex` block, naming the member.
- **Wire (`internal/adapter/vertexai`)**: `POST
  <base>/publishers/google/models/<m>:streamGenerateContent?alt=sse`, the key
  in `x-goog-api-key` only, never `Authorization`, never `?key=`; redirects
  refused. `Instructions` become `systemInstruction`, `Input` one user turn in
  `contents`. Settings map `max_tokens` to `maxOutputTokens`, `temperature`,
  `top_p` to `topP`, `seed`, `stop` to `stopSequences` (at most five),
  `presence_penalty` and `frequency_penalty`; any other setting is refused
  before the call. The SSE data events are concatenated with thought parts
  skipped, with a JSON-array fallback; an answer is complete only with a
  `finishReason`; a `promptFeedback.blockReason` is refused; empty text under
  `MAX_TOKENS` is allowed for the verify call alone.
- **Result**: `ModelReported` from `modelVersion` (a missing one is refused),
  `GenerationID` from `responseId`, `FinishReason`; `Provider` empty (not
  reported). Usage: prompt from `promptTokenCount`, completion from candidates
  plus thoughts, reasoning from `thoughtsTokenCount`, total, cached from
  `cachedContentTokenCount`; cache-write and cost not reported.
- **Errors**: `<host> answered HTTP <n>: <error.message, scrubbed>` with a hint
  per status: 401 or 403, the key was refused and a Vertex key works only on
  Vertex's own address for the project and location its organisation enabled;
  404, no such model at this project and location; 429, quota; 5xx, retry
  later. One shared key scrub runs on every path.
- **`ahoy connect`**: `--api openai|vertex`, `--project`, `--location` (default
  `global`). The base URL is derived: global is
  `https://aiplatform.googleapis.com/v1/projects/P/locations/global`, another
  location `https://L-aiplatform.googleapis.com/v1/projects/P/locations/L`.
  `--base-url` with `--project` or `--location` is refused; `--project` is 6 to
  30 lowercase characters starting with a letter; `--location` matches
  `^[a-z0-9-]{1,63}$`; `--model` is required and refused before the key is
  asked. With `vertex`, `--home none`, `--stream-usage` and `--guide` are
  refused. One `max_tokens: 16` verify call; the block is written only on
  success.
- **Runner refusal**: `internal/core/runner/config.go`'s model admission refuses
  a route to a provider whose kind is not `openai`, naming the kind and that
  runner agents carry their own harness configuration.
- **Proof**: `httptest` fakes of Vertex's HTTP API only; no test calls Vertex,
  since a live call costs money and is the person's to make.

### How each criterion is met

1. Connect writes the block and the key: step 5, over the verify call of step 4's adapter; the fake asserts the key arrived only in `x-goog-api-key`.
2. A 403 or 404 that echoes the key writes nothing and quotes the scrubbed message with the per-status hint: steps 3 (scrub) and 5.
3. `--api vertex` without `--model` is refused before the key is asked: step 5.
4. A judgement or a cold-reading role routed to a Vertex block makes one streamed call to the pinned address and the receipt names provider, both models, response id, finish reason and token counts, cost not reported: step 4.
5. A repository-layer Vertex block or keyed route is refused or skipped as an OpenAI-compatible one: step 4, through the unchanged provider read of step 2.
6. A `vertex` block with an `openai`-only member, a wrong path shape or plain http to another machine is refused naming the member: step 4.
7. A runner route to a Vertex provider is refused: step 4.
8. A redirect is refused unfollowed and an unreachable Vertex falls back to the host harness: steps 3 (redirect-refusing client) and 4 (dispatch fallback on `ErrUnreachable`).
9. Every block without an `api` member behaves as before: steps 1 and 2 are behaviour-preserving and land with the existing tests untouched.

## Footprint

- packages: internal/adapter/modelapi, internal/adapter/openaiapi, internal/adapter/vertexai, internal/core/oracle, internal/core/decide/judge, internal/core/runner/config.go, internal/surface/cli/ahoy_connect.go, internal/surface/cli/ahoy_credential.go, internal/surface/cli/ahoy.go, internal/README.md, commands/ahoy.md, commands/drain.md, commands/build.md, .abcd/development/brief/05-internals/02-adapters.md, .abcd/development/brief/05-internals/03-configuration.md, .abcd/development/brief/02-constraints/03-invariants.md, .abcd/development/decisions/adrs/README.md, docs/reference/cli
- tests: internal/adapter/modelapi, internal/adapter/openaiapi, internal/adapter/vertexai, internal/core/oracle, internal/core/decide/judge, internal/core/runner, internal/surface/cli/ahoy_connect_test.go

## Steps

1. **The seam types, behaviour-preserving**
   `internal/adapter/modelapi/modelapi.go` holds the neutral types, the
   `Option` set and the `Client` interface; `openaiapi`'s definitions become
   aliases of them. About 150 lines new and 80 changed.
   - packages: internal/adapter/modelapi, internal/adapter/openaiapi
   - tests: every existing openaiapi and oracle test passes untouched; a modelapi test of the options
   - needs: none
   - landed: 023ba8b2a437
2. **The kind registry, every call site through it, behaviour-preserving**
   `internal/core/oracle/kinds.go` with the `openai` entry alone, and
   `call.go`, `connect.go`, `connect_guide.go`, `localpin.go`, `pin.go`,
   `config.go`'s `Accepts` and the judge's `adapter.go` and `logprob.go`
   routed through it; `AdapterAdded` taken from the kind. About 250 lines over
   seven files.
   - packages: internal/core/oracle, internal/core/decide/judge
   - tests: every existing oracle and judge test passes untouched; registry tests that an absent api member resolves to openai and that the optional capabilities are reached only by type assertion
   - needs: 1
   - landed: 7937a554eaae
3. **The shared wire helpers**
   The key-scrub family, the call limits, `callError` and the
   redirect-refusing client move into `modelapi`, with forwarding shims in
   `openaiapi`; `ahoy_connect.go` and `ahoy_credential.go` use
   `modelapi.Scrub`. About 450 lines moved; split into 3a and 3b above 600.
   - packages: internal/adapter/modelapi, internal/adapter/openaiapi, internal/surface/cli/ahoy_connect.go, internal/surface/cli/ahoy_credential.go
   - tests: every existing scrub, limit and redirect test passes untouched; modelapi tests of the scrub over each key encoding and of a refused redirect
   - needs: 1
   - landed: 5733451f5302
4. **The Vertex adapter, wired**
   `internal/adapter/vertexai/client.go` and `stream.go`, the `vertex`
   registry entry, the `api` member and its refusals in `config.go`, and the
   runner refusal in `internal/core/runner/config.go`. The brief's
   `05-internals/02-adapters.md` and `03-configuration.md` and
   `internal/README.md` describe the seam and the kind.
   - packages: internal/adapter/vertexai, internal/core/oracle, internal/core/runner/config.go, internal/README.md, .abcd/development/brief/05-internals/02-adapters.md, .abcd/development/brief/05-internals/03-configuration.md
   - tests: httptest fakes of Vertex: the key only in x-goog-api-key, the request body, SSE and JSON-array answers, thought parts skipped, blockReason and a missing finishReason or modelVersion refused, the usage mapping, each error status's hint with the key scrubbed, a redirect refused; config tests of an unknown kind, each refused member, both path shapes and plain http to another machine; a repository-layer Vertex block refused or skipped; a runner route to a Vertex provider refused; a judgement routed to a Vertex block writing the receipt with cost not reported; an unreachable Vertex falling back to the harness
   - needs: 2, 3
5. **`ahoy connect --api vertex`**
   `--api`, `--project` and `--location` in `oracle/connect.go` and
   `surface/cli/ahoy_connect.go`, the derived address, the refusals, the one
   verify call and the write on success; the `ahoy --providers` board shows the
   kind; `docs/reference/cli` regenerated; a Vertex paragraph in
   `commands/ahoy.md`.
   - packages: internal/core/oracle/connect.go, internal/surface/cli/ahoy_connect.go, internal/surface/cli/ahoy.go, commands/ahoy.md, docs/reference/cli
   - tests: connect against a Vertex fake writes the keychain entry and the block with the derived global and regional addresses; a 403 or 404 echoing the key writes nothing and quotes the scrubbed message with its hint; a missing --model refused before the key is asked; --base-url with --project, --home none, --stream-usage and --guide refused with vertex; a malformed --project or --location refused
   - needs: 4
6. **The record**
   Accept adr-2612081302311943 and reword brief invariant 29 from binding the
   build to holding, naming the tests that hold it; `commands/drain.md` and
   `commands/build.md` say a Vertex block serves the judgements and not the
   builder or reviewers; a docs fidelity review recorded for HEAD; `spec
   close` with `Delivers: itd-2612081243126597`.
   - packages: commands/drain.md, commands/build.md, .abcd/development/brief/02-constraints/03-invariants.md, .abcd/development/decisions/adrs/README.md
   - tests: record-lint and docs-lint pass; the docs fidelity review is recorded for HEAD
   - needs: 5
