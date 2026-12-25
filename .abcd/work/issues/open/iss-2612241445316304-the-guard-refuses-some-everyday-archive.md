---
schema_version: 1
id: "iss-2612241445316304"
slug: "the-guard-refuses-some-everyday-archive"
severity: "minor"
category: "bug"
source: "agent-finding"
found_during: "reports on what slows building, testing and landing, 24 Dec 2026, twelfth round"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/scriptwrites.go"
remedy: "Have the ditto reading test for the extract option itself and not for any x, keep it behind `sudo`, and keep it beside a command that can neither make nor change the source; match cpio's two listing options by their openings, as tar's are; do not count the value of `--exclude`, which only leaves members out; the value of every other long option counts as today; and make the sentence on the command page say when a name is used. A test judges each line above and fails on today's refusal, and holds that every line refused today for a tree unpacked into the home folder is still refused."
---

The guard refuses some everyday archive and copy lines, written with the home folder as their destination, where the same work spelled another way is allowed. Read by judging the text with `abcd guard check` on the default branch at 48fddd3275 (24 December 2026); each refusal is `facilitator-store-write`. (1) `ditto go.mod ~/` is allowed, and is refused beside another command (`echo ok && ditto go.mod ~/`), behind `sudo` and with `--noextattr`: the reading that judges a plain copy by the file's name applies only to a line of one command that starts with ditto, and takes any option holding an x for the extract option (`fileNames`, internal/core/guard/scriptwrites.go). `cp` allows all three. (2) `tar -x -f a.tar -C ~ --exclude cache -C /tmp/x one` is refused and the same line with `--exclude=cache` is allowed: the separate value of a long option is counted as a member of the archive (`memberFollows`). (3) `cpio -i --li -D ~` and `--to-s` are refused, and `--list` and `--to-stdout` are allowed: the two are compared whole (`cpioTargets`), where tar's options are also matched by their openings. The command page (commands/guard.md) says `ditto` of a file that is there is judged by its name, which holds for the first form only. Any managed project has the same.
