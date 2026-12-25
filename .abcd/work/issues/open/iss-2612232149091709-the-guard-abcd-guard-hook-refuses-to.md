---
schema_version: 1
id: "iss-2612232149091709"
slug: "the-guard-abcd-guard-hook-refuses-to"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/scriptwrites.go"
remedy: "In the written-then-run rule only, treat a file that `go build -o` made, and that the line runs by its path, as any other compiled program. What stands at that path now is still read, since the build may fail. Still refused, shown before and after: a shell or `source` pointed at the file, and a file another command of the line also writes. Add a line to decision 11 of adr-2610091150447054, which blocks such a file whatever it is. Test: the line above, refused today, allowed after; `go build -o x.sh ./cmd/tool && bash x.sh`, refused before and after."
---

The guard (`abcd guard hook`) refuses to build a Go program and run it in one call: `go build -o bin/tool ./cmd/tool && ./bin/tool --version`. It takes the program for a script that the line has just written. The same with `gcc -o`, `go test -c -o` or `go run` is allowed. A quarter of the refusals under this rule in the transcripts read (52 of 202) are of this kind. Running the program in a second call works today, and so does `go run ./cmd/tool`. Seen with `guard check`, none run.
