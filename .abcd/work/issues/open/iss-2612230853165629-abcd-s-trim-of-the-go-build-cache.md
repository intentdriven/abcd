---
schema_version: 1
id: "iss-2612230853165629"
slug: "abcd-s-trim-of-the-go-build-cache"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/ahoy/worktree/cachetrim.go"
remedy: "First count a directory named <hex>-d in both places, sized by the files in it. Then trim it under the same keep rule, dated by its own modification time and read again just before removal, since a program may be running inside it. Amend the header of cachetrim.go, which says no directory is removed. Test: an old executable entry is counted and trimmed."
---

abcd's trim of the Go build cache neither counts nor removes cached executables, so the size it reports is short and neither the size limit nor the disk floor can reclaim them. Since Go 1.24 a cached executable is a directory whose name ends in -d. readCacheSubdir in cachetrim.go takes only regular files, and GoCacheSize in internal/core/machineload/disk.go does the same. Go's own five day trim still removes them. Such directories grow where go run or go tool is used often; one machine held 135 of them, 4.67 GiB by the latest measurement, against a limit of 100 GiB. Related: dcn-2611041338454498 rules that unused cache entries are deleted; iss-2610290717018523 says no directory is removed.

## Figures 2026-12-24, seventh round

At 01:50 GMT on 24 December the build cache held 23 GB of finished programs in 497 folders named `<hex>-d`, which the trim does not count (measured).

## Note, 25 December 2026, twenty-fourth round

By creation date, about 4 GB of the 22.3 GB that one build cache gained in an hour were programs that `go run` in the repository's own gates left behind, a new set for each state of the tree. Those gates could build into the tree's ignored folder for built programs, as `scripts/abcd.sh` does.

## Figures 2027-01-01

On 1 January a build cache held 1,448 folders named `<hex>-d`, 52 GiB in all, beside 99 GiB that `abcd ahoy worktree trim-cache` did count (measured). Together that is about 151 GiB where the trim saw 99, against the limit of 100 GiB named above. The earlier figures here were 4.67 GiB and, on 24 December, 23 GB. Proposed: repair this early, ahead of the other minor findings.
