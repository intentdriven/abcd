---
schema_version: 1
id: "iss-2612251722010994"
slug: "under-auto-the-guard-lets-github"
severity: "major"
category: "process"
source: "agent-finding"
found_during: "preparing the release, 2026-12-25"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/guard.go"
remedy: "While the mode read as for merges is auto, have the guard block the gh api, gh repo edit and ahoy remote apply shapes that can loosen a setting under one reserved id, and warn where the mode cannot be read."
resolution: "While facilitator.mode is auto the guard now refuses the shapes that can loosen a GitHub setting, under github-settings-person, and warns where the mode cannot be read. What the rule leaves open is listed in this record."
impact: additive
---

While facilitator.mode is auto no person watches the session. The shell guard refuses there, under github-settings-person, the commands that can loosen a GitHub setting: a gh api call, a gh repo edit or abcd ahoy remote apply --yes of the kinds listed below. Where the mode cannot be read it warns. The full check, which judges the direction of each change, is a separate piece of work (iss-2612111802085221).

## What the rule leaves open

The rule refuses these and passes everything else: a gh api call that deletes, replaces or patches a ruleset or a branch's protection (a first protection included), posts under a protection's restrictions, deletes vulnerability alerts or automated security fixes, patches or posts to the repository to change its visibility or default branch, to set any security_and_analysis field off or with a body from --input wherever that body is typed, or renames a branch; a GraphQL mutation typed on the line that rewrites or deletes a ruleset, or creates, rewrites or deletes a branch protection rule; a gh repo edit of the visibility or default branch, or turning secret scanning, push protection or advanced security off; and ahoy remote apply with its confirmation.

It catches mistakes, not intent: like the merge rule, it cannot hold against an agent that runs with the person's own credentials. What stays open is left to the full check (iss-2612111802085221).

gh's flags are read after the command: a gh line with a flag in front of its verb is refused in every mode, under gh-flag-before-verb, where a verb a rule reads follows.

The rule cannot judge which way a change goes, so it also refuses a change that only tightens, such as a PUT that adds a rule to an existing ruleset, a first protection of a branch, or making a repository private. A repository that lets a session on auto tighten by hand gets less than that grant from the guard: only the forms that add are left, a new ruleset, or a required status check or required signatures by POST, and the rest is asked or queued. The refusal says so.

Where facilitator.mode cannot be read the rule only warns, also while the person is away and nobody can answer, and a command inside a script then gets no warning.

Refusing instead while the person is away needs the away state in the guard. It is local and cheap to read (the away record, read by autonomy.AwayAt), but the guard's core cannot import that package, which imports the guard, so the front door has to hand it in as it hands in the mode: an option on the registry, a resolver in the command line's front door, and one line where each of the guard's two front doors loads the registry. The refusal would need its own text, naming the queue alone.

- Not seen: a change sent by anything but a gh command the guard can read; a command whose address, fields or program the line does not spell out; a change whose content is not on the line, a body for the repository itself aside; and a session in another checkout or on a host that runs no hook.
- Access: collaborators, teams, organisation settings, deploy keys, webhooks, apps and transfer.
- Actions: permissions, a token allowed to approve pull requests, environments, runners, secrets, variables and disabling a workflow.
- Security: the security settings the rule does not name, among them private vulnerability reporting, immutable releases, code scanning and publishing a Pages site.
- Harm that loosens nothing: a new ruleset that locks the owner out or stops landings, and archiving the repository.
