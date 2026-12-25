---
id: itd-2612100707088457
slug: a-person-tries-an-openai-compatible
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609081951381895, itd-2612081243126597]
related_intents: [itd-2611011230226453, itd-2612081252093459, itd-2612100728152309, itd-2612131636505927, itd-2609301918174237, itd-2610161621364075]
related_adrs: [adr-2612100728177286, adr-2612100728170293]
severity: minor
origin: researcher-authored
production_mode: hand-written
---

# A model with no harness builds and reviews through abcd's own guarded loop

## Press Release

> A person runs a drive's builder or reviewers, or both, on a model that has no coding harness of its own: Gemini reached with their own Vertex API key, or any model an OpenAI-compatible endpoint serves, a server on their own machine included. They point the implement stage or a review role of abcd drain --drive and abcd build at that model, and the lane runs as before: abcd's own loop sends the model the task and a small fixed set of tools, runs each command and write the model asks for inside the lane's worktree only after abcd's guard has judged it, and the same gates, the preflight and the landing judge the result. Today the API adapter serves only single-call steps such as judgements and cold readings (itd-2609081951381895, itd-2612081243126597), and a builder or reviewer runs only inside an agent harness, so a model reached by a key alone can neither build nor review. Nothing leaves the machine for any endpoint, local or hosted, until the person has opted in on their own machine. What the model spends on the person's key stays within the budget they set (itd-2611011230226453), and the run record names each role's model and route, so a person can compare what it landed and what it cost against the subscription's.

## Why This Matters

> The request came on 10 December: to test an API-only model as a builder. On 13 December the person widened it to the reviewers, and to Gemini on their own Vertex key as well as OpenAI-compatible endpoints (dcn-2612131637023499, dcn-2612131637154304). itd-2612081252093459 puts the builder and reviewers on another model through a command-line harness; this intent is for a model with no harness at all, so abcd's own loop must call the guard on every command and write the model makes. Building that loop once, with the provider behind an adapter, serves every such model rather than one harness per provider (dcn-2612131637296665).

## Mechanism

> We expect one loop to serve every harness-less model because a model that can call tools needs only three things a harness gives it: the conversation sent with the tool definitions, its tool calls read back, and someone to run them. The first two differ between providers only in wire shape (Gemini's generateContent takes function declarations and returns function-call parts; an OpenAI-compatible chat completion takes tools and returns tool calls), so they sit behind the adapter seam the Vertex intent built for single calls (itd-2612081243126597), one adapter per protocol. The third is abcd's: the loop asks the same guard judgement a harness's hook asks before each command or write, directly, so no harness setting can skip it. This would be shown wrong if a model's tool calls could not be mapped onto a small fixed tool set (read, list, write, edit, run a command) without losing what a lane needs; if a provider's tool calling failed often enough that a lane could not finish under the same gates as a harness builder; or if a command or write reached the worktree through the loop that the guard refuses through a harness's hook.

## Scope Conditions

- Models reached through a provider the person connected with `abcd ahoy connect`: first Gemini on Vertex AI with a Vertex API key, sent on generateContent with the key in a request header, never in the address (dcn-2612131637023499); then any OpenAI-compatible chat-completions endpoint with tool calling. A model without tool calling is refused before a lane starts.
- The roles are the builder (the implementer) and the reviewers, in `abcd build` and `abcd drain --drive` (dcn-2612131637154304). Single-call steps keep the single-call adapter, and the judge is not moved here.
- Every endpoint, a server on the person's own machine included, is used only after the person's opt-in to sending a lane's contents to a model endpoint, read from their own machine layer and never from a repository; there is no loopback exemption (dcn-2612131637173968, adr-2612100728170293).
- abcd's loop is the harness: every command and every write goes through abcd's guard before it runs, inside the lane's worktree, and a guard that crashes, times out or answers unreadably refuses (adr-2612100728177286). Reads and listings are confined to the lane's worktree and the run's own directories, as a harness launch is. A reviewer's loop is offered no write tool; its commands pass the guard as a harness reviewer's do, so it has the same shell reach a harness reviewer has, no less and no more.
- Commands the loop runs get an environment with no provider key in it. They run through the loop's own launch point, which the OS fence of itd-2610161621364075 must cover as it covers the runner's.
- For these roles the opt-in is what admits a file-reading agent to a provider that holds a key, in place of the self-contained-only rule of itd-2609081951381895 (DR5) and its machine override; whether the scan-before-send rule of itd-2609301918174237 also applies to what the loop sends is open question 4.
- Inside `drain --drive`, a route that spends the person's money waits on the budget of itd-2611011230226453.
- Live tests run only against the person's own Vertex key and a model served on the person's own machine, never a hosted sandbox someone else runs (dcn-2612131637177245); every other test runs against fake endpoints shaped on what those live runs recorded.
- A key is read only from the key homes provider setup already offers (itd-2609081951381895), and the key rules of dcn-2612081327573585 apply: never in argv or a record, scrubbed by value from everything the loop writes, and proven against a fake endpoint that echoes the key on every channel.

## Acceptance Criteria

- **Given** a lane whose builder is a model on a harness-less route, **when** the builder asks to run a command abcd's guard refuses, **then** the command never runs, and the builder is told the refusal as a harness's builder would be.
- **Given** a guard that crashes, times out or answers unreadably, **when** the builder or a reviewer on a harness-less route asks to run a command or write a file, **then** the call never runs, and the model is told it was refused.
- **Given** a lane whose builder or reviewer is a model on a harness-less route, **when** it asks to read or list a path outside the lane's worktree and the run's own directories, **then** nothing is read, and the refusal goes back to the model in place of the contents.
- **Given** a lane whose builder is a model on a harness-less route, **when** the builder asks to write a path outside the lane's worktree, **then** nothing is written, and the builder is told the refusal.
- **Given** a reviewer routed to a harness-less model, **when** it reviews a lane, **then** it is offered no write tool, its commands pass the guard as the builder's do, and its verdict is recorded with its model and route as a harness reviewer's is.
- **Given** a provider key held in one of the key homes, **when** the loop runs a command the model asked for, **then** the command's environment holds no provider key.
- **Given** a fake endpoint that echoes the key into its answers, its errors and the tool calls it returns, **when** a lane runs on it, **then** the key's value appears in no run record, log, file in the worktree, commit or pull request.
- **Given** a connected model whose provider offers no tool calling, **when** a lane's builder or reviewer is routed to it, **then** the lane is refused before it starts, naming the model.
- **Given** a Vertex provider connected with a Vertex API key, **when** a lane's builder or reviewer is routed to it, **then** the loop calls generateContent with the key in a request header, and the key never appears in an address, a run record, a log, a commit or a pull request.
- **Given** an OpenAI-compatible provider that holds a key, **when** the builder or a reviewer runs on it, **then** the key is read from one of the key homes abcd's provider setup already offers (itd-2609081951381895), and it never reaches a run record, a log, a commit or a pull request.
- **Given** a person who has not opted in, in their own machine layer, to sending a lane's contents to a model endpoint, **when** a lane's builder or reviewer is routed to any such endpoint, a server on the person's own machine included, **then** the lane is refused before any file's contents leave abcd, and the refusal names the opt-in.
- **Given** an opt-in written in a repository's configuration and not in the person's own machine layer, **when** a lane is routed to a harness-less model, **then** the opt-in is not honoured, and the refusal names the machine layer.
- **Given** a run whose builder or reviewers ran on a harness-less route, **when** its record is read, **then** each role names the model asked for, the model served and the route.

## Decisions

- dcn-2612131637023499: Gemini on Vertex reaches the builder and reviewers by a direct Vertex key through this loop, beside the Antigravity route.
- dcn-2612161407042520: the product thinker ruled on 16 December that the opencode route comes first: Gemini on Vertex reaches the builders and reviewers first through the opencode runner on opencode's own Vertex provider, under abcd's command check (itd-2612161413391767), and this loop stays the later route. It changes the order only; this draft's scope and criteria stand. That order no longer stands; the next entry says what replaced it.
- dcn-2612241135066951: the person replaced that order on 24 December. The opencode route is held, and the harnesses that follow are Codex, then Gemini on Vertex through Antigravity. This loop keeps the place dcn-2612131637296665 gave it, ahead of this account's own fixes. Whether Gemini on Vertex still comes through this loop waits for the probe that decision names and a further decision made on it; this draft's scope and criteria stand until then.

## Open Questions

1. **Whether the opt-in is one switch or one per endpoint.** One switch is simplest, but a person who opts in to test a local server has then also opted in for any other endpoint connected on the machine, a keyless remote one included; one opt-in per provider costs a setting per endpoint.
2. **Which fixed tool set the loop offers.** Read, list, write, edit and run a command is the smallest set a lane needs; a search tool saves turns, at the cost of one more call shape the guard judges.
3. **How a reviewer on this route meets the review rule of itd-2612131636505927**, which keeps reviews on the two strongest classes: whether a person's explicit route for a reviewer stands outside the class rule, or is refused unless it maps onto one of those classes.
4. **Whether what the loop sends is scanned and blanked before it leaves**, as itd-2609301918174237 designs for a file bundle. A harness builder today sends what it reads unscanned, so scanning would be stricter than the harness route; not scanning leaves a secret in a file the model reads free to reach the endpoint once the person has opted in.
5. **Whether a review that changed the lane's tree is refused.** A reviewer on either route can change files through the shell; refusing a review whose lane tree moved would close that for both routes.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
