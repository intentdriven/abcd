---
schema_version: 1
id: "iss-2612231632059983"
slug: "an-agent-that-fills-variables-with-read"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/payload.go"
remedy: "Add one helper for both readers, used only where the command is `read`, `mapfile` or `readarray` (`ifsReaders`): skip the word after an unquoted `<<<`, and of a word with `<<<` glued to a plain name keep the name alone. Do not use it for `eval`, `emulate`, `export` or `declare`. Test first: the refused lines pass with `<<<` spaced, glued to the text and glued to the name. Still held: `a=1x2; read IFS <<< x; echo $a`, the same with `read \"$n\" <<< x` and `read <<< x IFS`, `eval \"cat <<< $x; IFS=x\"`, and with the lab rule `read CDPATH <<< /x; cd build && make > make.log`. Also still held: one row where a quoted `<<<` is an argument before the name."
---

An agent that fills variables with `read` or `mapfile` from a here-string, such as `read -r a b <<< "$line"; echo $a`, is refused by the guard as `command-too-long`, with too many combinations, although the line is short. With `cd build && make > make.log` in place of the echo, it is refused as a write into a lab's records. Quoting the later variable gets past the first. `assignsIFS` (payload.go) and `setsNamesBut` (sourced.go), in internal/core/guard, take the word behind `<<<` for a name the command sets, though the shell only gives it to the command as input. The first refusal dates from v0.18.0, the second from v0.19.0. It is uncommon: of 102 distinct calls in one account's record that pair these with a here-string, a reviewer's test found one whose verdict the fix changes to allowed.

## Note, 25 December 2026

Judged as text on 25 December 2026 with a source build holding the default branch as it stood that morning; nothing was run. Still refused, though harmless: `read -r a b <<< "$line"; echo $a`, typed and in a script, as `command-too-long`; and `read -r a b <<< "$line"; cd build && make > make.log`, typed, as `lab-matrix-store-write`. The lines the remedy keeps held are still held. The Laravel Sail wrapper (`./vendor/bin/sail artisan test` and `./vendor/bin/sail up -d`) is still refused as `command-too-long`, and should run: it holds such a here-string read. In a copy with that one line replaced by a command that does nothing, both lines are refused as `interpreter-reads-stream`, so a repair of this record alone does not free the wrapper.
