---
schema_version: 1
id: "iss-2612241022584335"
slug: "on-a-computer-that-never-had-abcd-the"
severity: "nitpick"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/afterupdate/afterupdate.go"
remedy: "Where none of the three marks exists, `unseenNews` returns no news and writes nothing; `abcd update news --full` stays as it is. Record the change to the closed spec's rule as a decision, and in the brief's update chapter. Test, failing first: no marks, no news; with a `previous_tag`, news. `TestHookSessionStartUpdateNewsLineIsConstant` runs without any mark today: give it an older `news-seen`."
---

On a computer that never had abcd, the plugin's first session in a project not yet set up is told `an abcd update has news for this session`. The agent is to open its first reply with `abcd v0.19.2: 60 changes`. Nothing was updated. With no `news-seen`, `previous_tag` or `setup_version`, `unseenNews` (internal/core/afterupdate/afterupdate.go, line 310) takes the running release alone. The spec chose that range, but no record rules that a first install counts as an update: the audit of itd-2610161617096084 lists the case under `diverged`, and `hooks/bootstrap.sh` says a first install is not an update. Since v0.16.0.
