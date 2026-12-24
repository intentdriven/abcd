---
schema_version: 1
id: "iss-2612232247368712"
slug: "your-project-keeps-decisions-in-docs-adr"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/lifeboat/plan.go"
remedy: "In `copyRecord`, when the name is taken and the bytes differ, add an omission that names the file left out; equal files need no line. Name each sub-folder of a decisions folder that holds Markdown files as not read. Add `doc/adr` and `docs/architecture/decisions` to `convADRDirs` and to the list in the adapters chapter. Test first: the two storage files give one omission that names the second; the same file twice gives none; a file in a sub-folder is named."
---

Your project keeps decisions in `docs/adr` and in `docs/decisions`, and both hold a `0001-storage.md` with different text. The lifeboat gets the first one only (`internal/core/lifeboat/plan.go:150`). The list of omissions stays empty, and the coverage says `2 ADR(s)` and cites both. A decision one folder deeper, such as `docs/decisions/backend/0001-a.md`, is neither packed nor counted nor named. `commands/disembark.md` promises `any records deliberately left out, declared rather than dropped`. That the first file wins is chosen, and a unit test says that a duplicate is no lost record; that is right only where the two files are equal. Decisions in `doc/adr`, where adr-tools puts them, or in `docs/architecture/decisions` are not found; there the coverage is honest and lists the folders it searched. The source keeps every file. In releases since v0.2.0. Seen in small repositories.
