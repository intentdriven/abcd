---
schema_version: 1
id: "iss-2612231250167144"
slug: "on-debian-or-ubuntu-a-plugin-whose"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "hooks/pre-tool-use.sh"
remedy: "In the five hooks that try only when the binary is missing (four once iss-2612231250144846 is built, as the message hook then makes no try), run the bootstrap only if the marker was written: `if ( : > \"$r/.bootstrap.attempt\" ) 2>/dev/null; then ...; fi`. Only hiding the error would start a try on every message and command, with network calls for an install that cannot land. In session-start.sh use `( : > \"$r/.bootstrap.attempt\" ) 2>/dev/null || true`, since the bootstrap should still run there once. Test, failing first: a new TestBinaryHooksDoNotBlockOnAnUnwritableRoot in hooks_selfprovision_test.go runs the hooks under dash, where present, with a 0555 plugin root and no binary; all but session start exit 1 with their own line, or use a recorded abcd on PATH."
---

On Debian or Ubuntu, a plugin whose folder cannot be written and holds no binary blocks every message, shell command and file write, although docs/how-to/install.md says that a command still runs with a warning. Before the bootstrap, the hook scripts run `: > "$r/.bootstrap.attempt" 2>/dev/null || true`. The colon is a shell special built-in, so under dash the failed write ends the script with status 2 before `|| true`, and the host reads 2 as block. An abcd on PATH is never reached. Session start writes the marker even when the binary is there, so its rules reset and start checks are lost too. It is rare: a folder owned by root or mounted read-only. One reviewer ran a copy of the line under dash with writes denied and got status 2; no live host was tried. Older than the reviewed commits. Where the shell runs on past the failed write, as bash does, neither this marker nor `.bootstrap.slow` can be written, so on a slow line every command waits for the whole long try, up to about 450 seconds.
