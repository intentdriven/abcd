---
schema_version: 1
id: "iss-2612232004489599"
slug: "a-reader-who-follows-the-command-a"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/surface/cli/drain_move_summary.go"
remedy: "Make the constant `abcd implement step --run <run> --discard <lane>` (a row holds no run or lane to fill in), with `commands/drain.md` and the pinned test, in one change with iss-2612230003100633. That row is then 56 columns and a command is never cut, while both move tests hold every line to 52, so their width check must excuse commands. Test: the stuck-lanes row of an ended drain names `--run`; today it does not."
---

A reader who follows the command a finished drain prints for its stuck lanes is refused, and has to find each lane's run first. `abcd drain` names `abcd implement step --discard <lane>` (`drainDiscardCmd`), with no `--run`. Without it `Resolve` takes the one unfinished run in the checkout, and each hand-back leaves one, so with two or more stuck lanes the command exits 2 and lists the runs. Each run numbers its lanes from lane-1. It is the Run line when stuck lanes are the largest group. The tree of a drain still at work shows the same command, where it nearly always fails. With one unfinished run it works. Nothing is lost. The refusal was seen in a run; the summary's line was read in the code.
