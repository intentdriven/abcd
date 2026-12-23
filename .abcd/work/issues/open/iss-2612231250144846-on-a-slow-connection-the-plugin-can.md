---
schema_version: 1
id: "iss-2612231250144846"
slug: "on-a-slow-connection-the-plugin-can"
severity: "major"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "hooks/bootstrap.sh"
remedy: "Give each try one deadline over every network call and the gh check together, clearly below the host's 600 seconds before a command and session start's 240, so the hook always prints its own line. The download gets the rest. Add --connect-timeout 15. Call curl exit 28 slow only when bytes arrived (--write-out size_download): the message gives the seconds and names the terminal installer and the plugin folder to copy the binary to. With none, keep today's message and the marker. Every hook's own line names a slow connection too. A session-start try cut for time removes .bootstrap.attempt, so the next command tries with the longer limit. After a long try is cut, make no other that session and name the installer. A new decision names dcn-2609290000000009 and dcn-2609290000000010, keeps their ruling on the hooks' times, and says the message hook no longer starts a download: a try there can never finish on a slow line and only delays each message. Correct the brief, install guide and tests. A kept partial file is a later step with safeguards of its own. Test, failing first: in bootstrap_test.go, new TestBootstrapSlowDownloadFinishesUnderTheLongLimit and TestBootstrapCutDownloadNamesTheTimeout, and that a try's limits stay below each hook's own."
---

On a slow connection the plugin can never install its binary, so the rule loader and the command guard stay off unless an abcd on PATH stands in. hooks/bootstrap.sh gives curl 120 seconds for the whole download. The macOS arm64 binary of v0.19.0 is 55.7 MB, so it needs about 3.7 Mbit/s for the full two minutes. Below that, every try is cut, the partial file is deleted and the next try starts from nothing. The message blames a missing network or a missing release file. A plugin update brings an empty folder, so a computer that installed once can lose the binary again, and the older copy in its cache is not used. The brief and a comment in hooks_timeout_test.go say that a slow first download finishes under the ten-minute hooks. It does not, and this contradicts dcn-2609290000000010. The terminal installer sets no time limit. Older than the reviewed commits (August 2026). Read in the code by two reviewers; no slow download was tried.
