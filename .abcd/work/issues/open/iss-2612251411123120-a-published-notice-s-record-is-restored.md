---
schema_version: 1
id: "iss-2612251411123120"
slug: "a-published-notice-s-record-is-restored"
severity: "minor"
category: "ux"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 25 Dec 2026, twenty-second round"
origin: researcher-authored
production_mode: hand-written
found_at: "commands/embargo.md"
remedy: "Give abcd a verb that composes a published notice's public record, using the title and description that were published and the commits on file as its fix. A dry run prints the record before anything is written. The verb asks GitHub for the notice's state as it runs, and only a successful answer of published lets it write. Who runs it does not change: the person, as commands/embargo.md has it. Tests with a stand-in forge: published yields the record; any other state, or a read that fails, yields nothing."
---

A notice that has been published reaches the public ledger by hand work. abcd's intake and publish output names, under `restores`, the command that copies each record still missing. What it copies is the text taken at intake from the original report, so the author then revises its title, description and fix commits to match the published notice; for three notices on 25 December 2026 that was some ten minutes' work (estimate). The step exists in every repository that publishes notices.

iss-2610311242266907 asks for the same match of record and published notice from the opposite direction, with a summary made before publishing.
