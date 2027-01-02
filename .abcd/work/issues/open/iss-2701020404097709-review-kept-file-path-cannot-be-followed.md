---
schema_version: 1
id: "iss-2701020404097709"
slug: "review-kept-file-path-cannot-be-followed"
severity: "nitpick"
category: "ux"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/converse.go"
remedy: "Say how to find a kept file whenever its shown path differs from the real one, the --out case first; test first with a branch named after the project and with an --out path inside the checkout."
---

A review by a configured provider with a role can name the file it kept by a path that does not exist. ownMessage (internal/core/landreview/converse.go) takes the project of the connection out of the paths in a refusal. Where the branch or file name holds the name of that project, as a branch named after it does, the part of the path after the folders of abcd is masked. Where --out names a file inside the main checkout and outside those folders, the path is shown from the main checkout with the mask in it and without the note that the file lies beside the --out path. A project whose name is a word of the folder names of abcd has the same effect. The person cannot open the file the message points to; nothing leaks. Read in the code, not run.
