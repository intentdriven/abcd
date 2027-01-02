---
schema_version: 1
id: "iss-2612301119086027"
slug: "moving-the-commit-identity-removes-abcd"
severity: "minor"
category: "bug"
source: "user-observation"
found_during: "abcd ahoy install in a managed repository, 2026-12-30"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/identity/migrate.go"
remedy: "Before the move is asked, list the tracked files that name .abcd/config/identity.json, show them with the question and again in the closing report, and leave their text to the person"
resolution: "The tracked files that name the identity file are listed with the question about moving it, every one of them behind the explain key, and again in the closing report once it is gone. abcd edits none of them."
impact: fix
---

Moving the commit identity removes .abcd/config/identity.json and leaves in place the instructions that name it.

The step asks (stepIdentityMigrate in internal/core/ahoy/identity_establish.go), ApplyMigration in internal/core/identity/migrate.go records the identity on the person's machine and removes the file, and nothing looks for other mentions of its path. Neither the question, in either form, nor the closing report says what else refers to the file; the report only says the stored identity was removed.

Reproduced on v0.19.3 in a throwaway repository whose AGENTS.md and .abcd/work/CONTEXT.md told readers to use the file: after a yes both still did, and the output named neither as holding the path. The code is the same on main.

The main record of the setup questions is iss-2612301109114904.
