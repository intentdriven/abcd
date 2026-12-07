---
schema_version: 1
id: "iss-2612071542595793"
slug: "abcd-help-is-too-wordy-and-its-lines-run"
severity: "minor"
category: "ux"
source: "user-observation"
found_during: "person ran abcd --help"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/cli.go"
remedy: "Render abcd --help in the approved style: a title, one line on what abcd is, the usage line, the verb groups with a short phrase per verb that fits 52 columns, short flag help, and one line naming abcd <verb> --help; keep the full Short sentences (Writes and refuses) and the record-id and superseded-root prose behind abcd --help --agent and abcd <verb> --help, and keep the generated command pages and skill descriptions reading the same source"
resolution: "abcd --help is drawn in the CLI output style within 52 columns, with a short phrase per verb and flag; the full sentences and the root's prose stay behind abcd --help --agent"
impact: fix
resolved_by:
  commit: "5798d839f"
---

abcd --help is too wordy and its lines run far past the terminal: each verb's row carries its whole Short sentence with the Writes and refuses clauses (up to about 170 columns), the root help opens with two prose paragraphs about record ids and superseded plugin roots, and the flag help runs to several clauses. The person found it hard to read on 7 Dec 2026, in v0.18.2. It breaks the CLI output style approved on 4 Dec (52 columns, no prose, detail behind a flag).
