---
schema_version: 1
id: "iss-2612311109385221"
slug: "for-a-codex-profile-that-is-not-named"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/codex_profile.go"
remedy: "Name the profile in the printed probe command, as one quoted shell word, wherever it is not the default."
resolution: "Those refusals add --profile with the profile's name; for reviewer the printed text is unchanged, and a test holds both."
impact: fix
---

For a Codex profile that is not named reviewer, the launch refusals (no profile, config.toml missing or changed, no passing probe log for the installed version) printed the probe command without a profile name. The script then takes reviewer, so following the refusal made or rewrote that profile and left the named one as it was.
