---
schema_version: 1
id: "iss-2612232324160218"
slug: "abcd-library-ingest-path-records-where"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/memory/ingest.go"
remedy: "For a source outside the repository record its file name alone; the content hash already identifies the source. Leave paths inside the repository and web addresses as they are, and leave pages already written alone. Test, seen failing first: an ingest of a file from a folder outside leaves no folder name in the page or the index, and a second ingest of the same file is still recognised."
---

`abcd library ingest <path>` records where the source lay, as a path relative to the repository (`materialFromLocal` in `internal/core/memory/ingest.go`, line 890). For a file outside the repository, the page and `.abcd/memory/.sources_index.json` then hold a path such as `../../clients/acme/board-plan.md`. It names folders that do not belong to the project, and it helps nobody on another computer. The account's name is masked, the other folders are not. The plain answer does not show the path; `--json` does. In a repository that tracks `.abcd/` the path is committed with the page. The relative form was chosen to keep absolute home paths out (iss-81). Seen with an invented file. In this form since v0.4.0. The draft itd-2610141646467500 would keep ingested pages private until a person promotes them, but a promoted page would still hold the path.
