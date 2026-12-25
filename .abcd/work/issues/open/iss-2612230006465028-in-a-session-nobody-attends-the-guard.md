---
schema_version: 1
id: "iss-2612230006465028"
slug: "in-a-session-nobody-attends-the-guard"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/hostheld.go"
remedy: "In hostheld.go, let a closing brace end the group when the words before it are fi, done or esac, and no others. Let funcParen skip one leading function word when the body is a brace group, and keep refusing function name()(...). Add the refused forms to TestHostHeldShapes as clean, with { echo fi } and the subshell body as still refused, each seen to fail first. Check the first form against bash 3.2, which macOS ships."
---

In a session nobody attends, the guard refuses some ordinary one-line shell functions as unreadable. Three forms are affected: a closing brace straight after fi, done or esac with no semicolon, as in f() { if true; then echo a; fi }; the function keyword with parentheses followed by a [[ test on the same line; and the same keyword form with some regular expressions. Both shells should read them alike. For the first form POSIX says so, since a reserved word is recognised straight after fi, done or esac; none of the three was tried in a shell. The agent has to rewrite the line, and an attended session is not affected.

Added 24 December 2026: one more everyday line is refused, `rm -f build/out.txt 2>>"$LOG"`, as a delete of a variable path. Only the redirection holds the variable. In `heldWordsUnfixed`, skip a redirection operator and the word after it. Rows in `TestHostHeldShapes`, seen to fail first: this line is clean; a variable delete target, and a substitution in the redirection, stay refused. It is rare.
