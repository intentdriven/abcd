---
schema_version: 1
id: "iss-2612222356266025"
slug: "abcd-experiment-resume-lists-runs-twice"
severity: "nitpick"
category: "tech-debt"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/experiment/resume.go"
remedy: "Pass the runs PrepareResume has already listed into the unfinished scan, which the fix for the miscounted runs needs as well. In lab.List find the store and the root commit once and open each lab from that. Do not cap the unfinished scan, because a cap could hide an old unfinished run."
---

abcd experiment resume with no run named does its listing twice. PrepareResume lists every experiment run and then calls Unfinished, which lists them all again, and each listing opens every lab of the repository, design and matrix labs included, with a git process for each lab. The same per-lab git process makes the limit of 60 labs in Earlier untrue, since every lab is opened before the limit applies. The cost is small at the numbers of labs seen today.

## Note, 23 December 2026: bare `abcd lab` has the same process per lab

lab.List (internal/core/lab/lab.go) opens each lab through a lookup that finds the store again, with one git process, and reads the index again, so bare `abcd lab` with 48 labs started 49 identical git processes out of 51 and took about 0.7 s, measured once. The remedy's step for lab.List covers it, and a test that fails today is that List starts as many git processes for three labs as for one. This is older than the reviewed commits.
