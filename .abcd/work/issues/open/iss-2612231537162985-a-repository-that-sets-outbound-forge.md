---
schema_version: 1
id: "iss-2612231537162985"
slug: "a-repository-that-sets-outbound-forge"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/forge.go"
remedy: "In `forgeOptIns`, read each key by itself, so that a wrong type in `declare_mentions` leaves `forge` as it is. Do not keep the partly filled struct after an error, since `json.Unmarshal` does not promise the remaining fields. When either key is present and is not true or false, say so in one line on standard error and in the report of `abcd ahoy`, naming that key. What stays: only the JSON boolean true turns a check on. Test, in both key orders: with `forge: true` and `declare_mentions: \"true\"`, a body with a session address is still refused, and `abcd ahoy` does not say that `forge` is something other than true. See it fail first."
---

A repository that sets `outbound.forge: true` loses the whole check of pull request and issue text, so `gh pr create` lets a session address or a tool footer through, when `outbound.declare_mentions` in `.abcd/config.json` has a wrong type, such as "true" in quotes. The guard prints nothing. `forgeOptIns` (`internal/core/guard/forge.go`) decodes both keys in one `json.Unmarshal` and returns false for both on any error. `abcd ahoy` also reads the file by another route: with `outbound.hook` on, it says that `outbound.forge` is set to something other than true, which is false, and `abcd ahoy install --outbound`, which it names, writes nothing for `forge`, already true. With `outbound.hook` off or absent, it says nothing about it. Only a hand edit reaches this, since `ahoy install` never writes `declare_mentions`: rare. A null causes no error, and the guard's other rules stay on. `abcd guard check` refused a `gh pr create` line with `true` and allowed it with `"true"`. The report of `abcd ahoy` was read in the code; no test was run.

Added 23 December 2026: there is a second way into the same state. When `.abcd/config.json` cannot be parsed, `forgeOptIns` (`internal/core/guard/forge.go`) answers that the repository did not opt in, and the guard lets a `gh pr create` line with a session address through without a word. Seen with conflict markers left in the file after a merge, and with one comma too many; before the edit the same line was refused. The guard's other rules hold: a force push was still refused. `abcd ahoy --list` does say that the file could not be parsed; the session start says nothing. It is also now seen, not only read, that with `declare_mentions` set to "true" in quotes `abcd ahoy` calls `outbound.forge` something other than true. The check exists since v0.15.0. For the repair: reading each key by itself does not help here. When the file exists and cannot be read or parsed, and the line posts to the forge, print one line on standard error: the text was not checked, because `.abcd/config.json` does not parse. Do not refuse, since the guard cannot know whether the repository opted in. Test with conflict markers: the line appears for `gh pr create`, not for `git status`, and a repository without the file stays silent.
