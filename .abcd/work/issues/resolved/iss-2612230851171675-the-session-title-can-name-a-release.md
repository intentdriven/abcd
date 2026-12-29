---
schema_version: 1
id: "iss-2612230851171675"
slug: "the-session-title-can-name-a-release"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/copies/copies.go"
remedy: "In TitleSuffix and Outdated, use the answering plugin copy's BinaryVersion when it is set, and leave StartLine as it is. Test: an answering root whose manifest is older than its binary is titled with the binary's release and is not called outdated when that release is the newest."
resolution: "The session title names the running binary's release, read from the binary itself, so a plugin whose manifest is behind its binary, one loaded from its folder included, is titled with the release it runs and is called outdated only when that release is older than another installed copy. The board and the start line read each copy's manifest as before."
impact: fix
resolved_by:
  commit: "ae50e918bd"
---

The session title can name a release that is not the one running. When a plugin root's binary differs from its manifest, the binary's release is stored in BinaryVersion, but TitleSuffix in copies.go prints only the manifest's version and Outdated reads only that too. The session start line also says nothing when every manifest agrees, which matches the wording of the intent; the title is the fault. This was found by reading; no test was run. It needs a root whose binary and manifest differ, which the bootstrap can produce by taking the newest release, usually a binary newer than the manifest. The title can then even say outdated, when another copy already holds that release, of a session that runs it. Related: iss-2611251828533623 covers that cause, and itd-2611251834407931 the title.
