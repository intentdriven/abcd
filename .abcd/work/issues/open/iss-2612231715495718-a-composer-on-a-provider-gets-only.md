---
schema_version: 1
id: "iss-2612231715495718"
slug: "a-composer-on-a-provider-gets-only"
severity: "minor"
category: "bug"
source: "agent-observation"
found_during: "reports on what slows building, testing and landing, 23 Dec 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/ship.go"
remedy: "Say in the assembled part of the prompt what was sent, or send the text of each record, and refuse the provider route where neither holds."
---

A release composer that is routed to a provider is sent the emitted cut as its whole input, with no tools. For each record it has the id, path, impact, title and opening paragraph, never the record itself, although its prompt tells it to read each record at its path (`agents/release-changelog-composer.md:45`; the provider branch in `internal/surface/cli/ship.go`, lines 629 to 649 in the tree prepared for the next release; the title and opening paragraph are the record fields at `internal/core/changelog/shipped.go:59-65`). The press release of an intent is not sent either, although the prompt asks for its quote word for word. The checks on the answer look at which records it cites, and that a quote is verbatim, not at whether a line says what its record says. Found by reading; not run against a provider. Any project that routes its composer to a provider has the same.

## Figures 2026-12-23, fourth round

Reported on 23 December of composing a release, with no provider named: the composer has no sheet with each record's resolution and impact. A sheet in the emitted cut would serve both cases.
