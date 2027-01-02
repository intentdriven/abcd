---
schema_version: 1
id: "iss-2701020404102421"
slug: "review-left-folder-path-cannot-be"
severity: "nitpick"
category: "ux"
source: "agent-finding"
found_during: "reading recent changes"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/landreview/converse.go"
remedy: "Where the masked path of a folder differs from the real one, add words that find it without the name, such as the last part of its name and where temporary folders lie; test first with a temporary folder named after the project."
---

A review by a configured provider with a role can name a folder it could not remove by a path that does not exist. sayNotRemoved (internal/core/landreview/converse.go) masks the project of the connection in the path of each folder; where the path of the temporary folder holds that name, not_removed in --json, the left: line and the error all show a mask inside the path, with no other way given to find the folder. commands/land.md says to tell the user to remove it, and the person cannot tell which folder that is. Read in the code, not run.
