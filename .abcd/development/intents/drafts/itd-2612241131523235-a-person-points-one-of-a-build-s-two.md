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

> Each change abcd builds is reviewed twice, once for its code and once for security. A person can now have one of those two reviews done by a model they have connected to abcd, as long as abcd can tell it apart from the model that wrote the change: one running on their own computer or, once they allow it and have set a spending limit, Gemini on Vertex. They name the review and the model in their own settings, place that model in the class they trust with that review, and nothing else has to be installed. abcd sends that model the whole review in one request, with secrets blanked out first, and records its verdict like any other. The reviewer can run nothing and change nothing, because all it receives is text. The run's record says which model answered, what it used, and that it saw only what it was sent.

## Why This Matters

> A second model family catches what the first one misses, and reviews on another provider leave more of the person's Claude subscription for building. Today that takes a coding tool abcd can start and guard for each model family, and each one is a project of its own.
>
> Most of what is needed without one already exists, in two halves that do not meet:
>
> - `abcd land review` sends a branch to any connected provider in one call, blanks secrets and refuses private names and embargoed material (`internal/core/landreview/landreview.go`). A person runs it by hand; no build does.
> - The build loop already writes a whole review as one self-contained request and records the answer through the normal receipt (`reviewRequest` and `DriveReview`, `internal/core/implement/loop/validate.go`). Its one destination is RepoPrompt (`internal/core/oracle/review.go`). The blanking and the refusals belong to the hand-run review, and this intent brings them to the loop's request.
>
> This intent joins them.

## Mechanism

We expect a connected model to give a usable review from one request because the loop already sends reviews in that form and `abcd land review` already returns verdicts the landing gate accepts. It would be shown wrong if, over the first twenty lanes reviewed this way, most of the reviewer's blocking findings were about code it had not been sent, or if its answers were often unusable as a return.

## Scope Conditions

- The provider is a block the person connected in their own settings, of the OpenAI-compatible or the Vertex kind.
- The first step reaches only a model on this computer that needs no key. A provider off this computer waits for the person's ruling in open question 1, because a standing ruling keeps a role that reads files off a provider that holds a key when it is reached by a plain request (ruling DR5, `internal/core/oracle/selfcontained.go`; kept for this path by dcn-2612162157128120), and dcn-2610020000000025 sends material off this computer, with a key or without one, only on the person's own list and under their cap.
- The model stands, by the person's own settings, in the class the review is set to use, and the class's own model stays with every other role, review and run. That is how a review by another family counts towards the two a landing needs (dcn-2612181440277656, kept by dcn-2612230812482298). How the settings say it is open question 5.
- The review belongs to `abcd build` or to a drain lane a session started. The unattended drive keeps every role where it is today.
- The change, its touched files and the review's instructions fit the model in one request.
- A model on the person's own computer is one whose served context abcd can confirm before sending.

## Acceptance Criteria

Proposed by the technical facilitator on 2026-12-24 and not yet confirmed by the person.

- **Given** the person's own settings point one reviewer role at a connected provider and model, **when** a lane reaches its reviews, **then** that provider receives one review request for that role, and before it only the calls that check the request fits the model, which go to the same provider and hold nothing the review request does not, the other role runs where it did before, and both verdicts are recorded through the same receipt.
- **Given** a provider that is not on this computer, or one on this computer that needs a key, **when** a run would send it a review and the person's ruling in open question 1 is not recorded, **then** nothing is sent and the run says why; once it is recorded and allows that provider, one off this computer must also stand on the list, kept by the person, of providers that may be sent files, and takes only the fixed list of parts below, blanked and under the person's size cap (dcn-2610020000000025); a change that holds a file outside what may be sent, or a request over that cap, sends nothing, and the host runs the review with a receipt saying why; and both kinds of provider work through the same setting and leave the same fields in the record.
- **Given** a connected model whose name abcd cannot tell apart from the writer's (a family it does not know, or no version where the family is the same), **when** a run starts, **then** it is refused, naming the model, before anything is built or sent.
- **Given** a connected model that the person's own settings do not place in the class this review is set to use, **when** a run starts, **then** it is refused, naming the model and that class, before anything is built or sent; no repository setting, flag or environment variable places a model for this, and abcd never moves the review to a smaller class to make the model fit.
- **Given** a connected model placed in a class for one review, **when** another role, another review of the same run, another run or the unattended drive uses that class, **then** it gets the model it got before the connected one was named.
- **Given** a review request, **when** it is sent, **then** it holds the role's instructions, the lane's title, branch, brief, reports and resolution notes, its commit messages, the whole diff and the text of each touched file as the reviewed commit holds it, and it offers the model no tool.
- **Given** a secret abcd's scanner detects in any part of the request that comes from the lane (every part the criterion above names but the role's instructions), **when** the request is sent, **then** the provider receives a placeholder in its place and the record counts what was blanked.
- **Given** any part of the request holding what a hand-run `abcd land review` refuses to send (every refusal it makes, a private name, embargoed material, a secret-named file, a binary file and an oversized one among them), **when** the review is due, **then** nothing is sent, the host runs the review, and the record says which check refused it, without repeating the matched text.
- **Given** a provider named for a review in a repository's settings, a flag or an environment variable but not in the person's own settings, **when** the review is due, **then** nothing is sent there and one line names the person's file. This holds for a provider that needs no key as well, where a repository's route otherwise wins.
- **Given** a repository whose settings say its reviews stay with the host, **when** the person's settings point a reviewer role at a provider, **then** nothing is sent there for that repository and the record says so.
- **Given** the unattended drive, **when** a lane reaches its reviews, **then** nothing is sent to a connected provider, whatever the settings say.
- **Given** settings that leave no reviewer able to open the lane's files (both roles pointed at providers of this kind, or one pointed there while the other is sent as a request too), **when** a run starts, **then** it is refused, naming the setting to change. Where a role has two reviewers, the setting names which of the two the provider answers for.
- **Given** a model that wrote any part of the lane, **when** it is asked for or the provider reports it as the one that answered, **then** its review does not count; and **given** a provider that reports no model, or one other than the model asked for and its names in the person's own settings, **when** the answer is read, **then** it is not recorded as a pass either, and the host runs the review. Who wrote the lane, and which model was asked and answered, are read from abcd's own run records and the provider's response, never from text in the lane or in the answer.
- **Given** an answer with no verdict, more than one, or a verdict naming another commit, or one the provider stopped before its end (its length limit, a content filter, a refusal or an error), **when** it is read, **then** it is not recorded as a pass, whatever verdict it carries.
- **Given** a provider that is down or answers unusably, **when** the review is due, **then** the host runs it instead, under the same checks on who may review, the unusable answer is kept, and the receipt names it, says why it was not used and says which verdict it carried, if any.
- **Given** a request larger than the model's confirmed size or abcd's own limit, **when** it would be sent, **then** nothing is cut or sent, and the host runs the review with a receipt saying why.
- **Given** a model on this computer whose served context abcd cannot confirm, **when** a run starts, **then** it is refused, naming the setting that pins it.
- **Given** a provider that bills per use and has no spending limit abcd enforces, **when** a run starts, **then** it is refused before anything is built, naming the limit to set.
- **Given** a provider at its spending limit, **when** the review is due, **then** no request is sent, the lane waits, and the record says until when.
- **Given** a finished review of this kind, **when** the run's record is read, **then** it names the provider, the model asked for, the model that answered, the tokens, the cost where it is known, and that the reviewer saw only what it was sent; for a server on this computer it also says that abcd cannot tell whether that server passes requests on.
- **Given** a provider with a key, once open question 1 allows one, **when** a review runs against a stand-in that echoes the key back, **then** the key is in no record, return, log or message.

## What's Out of Scope

- A reviewer or builder that opens files or runs commands on a model with no coding tool: itd-2612100707088457.
- Starting another vendor's coding tool: itd-2612081252093459, itd-2612090324132384 and itd-2612090324148809. The person's order for those tools (dcn-2612241135066951) does not reach this intent, which starts none. The opencode route itd-2612161413391767 is held under the same ruling, and nothing here waits for it.
- The unattended drive, which needs its own opt-in from the person.
- Enforcing a spending limit on hosted providers of the OpenAI-compatible kind: iss-2612181504252516. A Vertex account waits for the spending ledger, itd-2612232132490271, as well as for open question 1. <!-- record-lint: forward-looking -->

## Open Questions

1. **May a review's files go in one plain request to a provider off this computer, or to one on it that needs a key?** For the person, who may answer the two differently. The ruling of 16 December (dcn-2612162157128120) lets a role that reads files use a provider with a key only through a runner that opens the files itself, and keeps a plain request free of files. `abcd land review` already sends a branch's files that way, on the person's own command, one branch at a time. This intent would do it for every lane of a build, so it conflicts with that ruling until the person amends it. The proposal is to allow it for this one request: a fixed list of files, blanked, under the person's size cap, to a provider named in their own settings, and to allow a server on this computer that needs a key on the terms of one that needs none. The second part needs more than this answer: invariant 33 counts any provider named with a key as one that spends money, so the spending criterion above would still refuse such a server until the person also has that invariant changed or a spending limit that abcd enforces covers it. Without the first part, the intent serves only models on this computer that need no key.
2. **Which review goes to the connected model.** The security review benefits most from opening other files, so code review looks the better first candidate. It is the person's choice, made in their own settings; nothing here waits for it but the first live run.
3. **What happens at a spending limit.** The criterion above has the lane wait, as adr-2611011231015519 says. A later ruling (dcn-2612162209013414) has the role carry on in the person's session, and the amendment it needs is not written. Planning follows whichever stands then.
4. **Whether naming the provider for a review is consent enough to send it a lane's contents.** dcn-2612131637173968 asks for an opt-in for every endpoint, this computer's included, for the larger loop. The proposal is that naming the provider in the person's own settings is that opt-in.
5. **How do the person's settings place a connected model in a class for one review?** For the person, since which model stands in a class is theirs. The ruling dcn-2612181440277656 speaks of the class map, but a class there holds one model for every role, review and drive that uses it, so naming the connected model there would move all of them. The proposal is a setting of its own in the person's file that names the model, the one review and the class it stands in. Nothing is planned on this intent before the answer.

## Typed Links

- conflicts with dcn-2612162157128120, which keeps ruling DR5 for a plain request, until open question 1 is answered.
- keeps dcn-2612181440277656 and dcn-2612230812482298: a review by another family counts towards a landing only through the person's review classes. Whether a review may ever fall to a smaller class stays the person's open question, and nothing here depends on its answer.
- refines itd-2612100728152309: this is one of its ways to route a reviewer.
- builds on itd-2609081951381895 and itd-2612081243126597 (the two provider kinds) and itd-6 (the one-request review in the build loop).
- related to itd-2609301918174237: its fixed bundles for remote providers do not list the two reviewers, so its refusal of an agent with no list governs them until open question 1 is answered. If the answer allows a provider off this computer, the parts named in the criteria above become this review's list, and that draft's criterion takes them in with the same change. The blanking and the refusal to cut a bundle short are taken from it.
- related to itd-2612181618023425: abcd writing every reviewer's brief. Whichever lands second takes the other's brief.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._
