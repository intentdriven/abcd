---
id: itd-2612241131523235
slug: a-person-points-one-of-a-build-s-two
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: [itd-2609081951381895, itd-2612081243126597, itd-6]
refines: [itd-2612100728152309]
related_intents: [itd-2612100707088457, itd-2609301918174237, itd-2612181618023425, itd-2612161234177016, itd-2612161413391767]
related_adrs: [adr-2612100728170293, adr-2611011231015519, adr-2612081302311943, adr-2610222222326104]
severity: minor
impact: additive
origin: researcher-authored
production_mode: hand-written
---

# A review runs on a connected model, with no coding tool

## Press Release

> Each change abcd builds is reviewed twice, once for its code and once for security. A person can now have one of those two reviews done by any model they have connected to abcd: one running on their own computer, one behind an OpenAI-compatible service, or Gemini on Vertex. They name the review and the model in their own settings, and nothing else has to be installed. abcd sends that model the whole review in one request, with secrets blanked out first, and records its verdict like any other. The reviewer can run nothing and change nothing, because all it receives is text. The run's record says which model answered, what it used, and that it saw only what it was sent.

## Why This Matters

> A second model family catches what the first one misses, and reviews on another provider leave more of the person's Claude subscription for building. Today that takes a coding tool abcd can start and guard for each model family, and each one is a project of its own.
>
> Most of what is needed without one already exists, in two halves that do not meet:
>
> - `abcd land review` sends a branch to any connected provider in one call, blanks secrets and refuses private names and embargoed material (`internal/core/landreview/landreview.go`). A person runs it by hand; no build does.
> - The build loop already writes a whole review as one self-contained request and records the answer through the normal receipt (`reviewRequest` and `DriveReview`, `internal/core/implement/loop/validate.go`). Its one destination is RepoPrompt (`internal/core/oracle/review.go`), and the request is not blanked before it leaves.
>
> This intent joins them.

## Mechanism

We expect a connected model to give a usable review from one request because the loop already sends reviews in that form and `abcd land review` already returns verdicts the landing gate accepts. It would be shown wrong if, over the first twenty lanes reviewed this way, most of the reviewer's blocking findings were about code it had not been sent, or if its answers were often unusable as a return.

## Scope Conditions

- The provider is a block the person connected in their own settings, of the OpenAI-compatible or the Vertex kind.
- The review belongs to `abcd build` or to a drain lane a session started. The unattended drive keeps every role where it is today.
- The change, its touched files and the review's instructions fit the model in one request.
- A model on the person's own computer is one whose served context abcd can confirm before sending.

## Acceptance Criteria

Proposed by the technical facilitator on 2026-12-24 and not yet confirmed by the person.

- **Given** the person's own settings point one reviewer role at a connected provider and model, **when** a lane reaches its reviews, **then** that provider receives one request for that role, the other role runs where it did before, and both verdicts are recorded through the same receipt.
- **Given** a provider of the OpenAI-compatible kind and one of the Vertex kind, **when** each is given the same lane to review, **then** both work through the same setting and leave the same fields in the record.
- **Given** a review request, **when** it is sent, **then** it holds the role's instructions, the lane's brief and reports, the whole diff and the current text of each touched file, and it offers the model no tool.
- **Given** a lane holding a secret abcd's scanner detects, **when** the request is sent, **then** the provider receives a placeholder in its place and the record counts what was blanked.
- **Given** a lane that a hand-run `abcd land review` would refuse to send, for a private name, embargoed material or a secret-named file, **when** its review is due, **then** nothing is sent and the record says which check refused it, without repeating the matched text.
- **Given** a provider named for a review in a repository's settings, a flag or an environment variable but not in the person's own settings, **when** the review is due, **then** nothing is sent there and one line names the person's file.
- **Given** both reviewer roles pointed at providers of this kind, **when** a run starts, **then** it is refused, naming the setting to change, so that one reviewer can always open the lane's files.
- **Given** a model that wrote any part of the lane, **when** it is asked for or reports itself as the reviewer, **then** its review does not count.
- **Given** an answer with no verdict, more than one, or a verdict naming another commit, **when** it is read, **then** it is not recorded as a pass.
- **Given** a provider that is down or answers unusably, **when** the review is due, **then** the host runs it instead and the receipt says so and why.
- **Given** a request larger than the model's confirmed size or abcd's own limit, **when** it would be sent, **then** nothing is cut or sent, and the host runs the review with a receipt saying why.
- **Given** a model on this computer whose served context abcd cannot confirm, **when** a run starts, **then** it is refused, naming the setting that pins it.
- **Given** a provider that bills per use and has no spending limit abcd enforces, **when** a run starts, **then** it is refused before anything is built, naming the limit to set.
- **Given** a provider at its spending limit, **when** the review is due, **then** no request is sent, the lane waits, and the record says until when.
- **Given** a finished review of this kind, **when** the run's record is read, **then** it names the provider, the model asked for, the model that answered, the tokens, the cost where it is known, and that the reviewer saw only what it was sent.
- **Given** a provider's key, **when** a review runs against a stand-in that echoes it back, **then** the key is in no record, return, log or message.

## What's Out of Scope

- A reviewer or builder that opens files or runs commands on a model with no coding tool: itd-2612100707088457.
- Starting another vendor's coding tool: itd-2612081252093459, itd-2612090324132384 and itd-2612090324148809. The person's order for those tools (dcn-2612241135066951) does not reach this intent, which starts none. The opencode route itd-2612161413391767 is held under the same ruling, and nothing here waits for it.
- The unattended drive, which needs its own opt-in from the person.
- Enforcing a spending limit on hosted providers of the OpenAI-compatible kind: iss-2612181504252516. Until it does, only a server on this computer that needs no key, or a Vertex account under itd-2612232132490271, can be used here. <!-- record-lint: forward-looking -->

## Open Questions

1. **Which review goes to the connected model.** The security review benefits most from opening other files, so code review looks the better first candidate. It is the person's choice, made in their own settings; nothing here waits for it but the first live run.
2. **What happens at a spending limit.** The criterion above has the lane wait, as adr-2611011231015519 says. A later ruling (dcn-2612162209013414) has the role carry on in the person's session, and the amendment it needs is not written. Planning follows whichever stands then.
3. **Whether naming the provider for a review is consent enough to send it a lane's contents.** dcn-2612131637173968 asks for an opt-in for every endpoint, this computer's included, for the larger loop. The proposal is that naming the provider in the person's own settings is that opt-in.

## Typed Links

- refines itd-2612100728152309: this is one of its ways to route a reviewer.
- builds on itd-2609081951381895 and itd-2612081243126597 (the two provider kinds) and itd-6 (the one-request review in the build loop).
- related to itd-2609301918174237: its fixed bundles for remote providers do not list the two reviewers; the blanking and the refusal to cut a bundle short are taken from it.
- related to itd-2612181618023425: abcd writing every reviewer's brief. Whichever lands second takes the other's brief.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
