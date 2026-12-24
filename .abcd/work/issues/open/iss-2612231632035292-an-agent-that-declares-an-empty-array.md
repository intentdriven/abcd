---
schema_version: 1
id: "iss-2612231632035292"
slug: "an-agent-that-declares-an-empty-array"
severity: "minor"
category: "bug"
source: "impl-review"
found_during: "code review of the commits of 7 to 20 December 2026"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/guard/tokenize.go"
remedy: "Do not mark a definition where the paren opens an array after a plain `=`, not `+=`, and the command's first word past reserved words is `declare`, `typeset`, `local`, `export` or `readonly`, unquoted (let the tokenizer note these in `keywords`, as it notes `function`). Everything else stays held, including a line that gives several names before one `()`. Test first, in functionkeyword_test.go: each refused spelling passes, also inside `if`, a case arm, a function and `bash -c`, and so does a script holding `local -a failed=()`; a hazard after such an array still blocks under its own id; with the lab rule armed, `declare out=(); make > make.log` passes."
---

An agent that declares an empty array with a declaring word, such as `declare -a files=()` or `local -a files=()`, is refused by the guard as holding a function it cannot read (`function-form-unread`). A project script that holds one, run by its path, is refused too. The message says how to write a function, and there is none. `files=()` and `local files=()` pass. In `tokenize` (internal/core/guard/tokenize.go), an empty `()` marks a definition without asking whether the paren opens an array. A later relative write on such a line can also be refused as a write into a lab's records. Since v0.18.0. In one account's record of 241,020 distinct shell calls, 7 held the form and one everyday call was refused for it. Shown with `abcd guard check` and in a reviewer's test.
