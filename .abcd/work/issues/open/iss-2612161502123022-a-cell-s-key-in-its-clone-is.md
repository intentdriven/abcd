---
schema_version: 1
id: "iss-2612161502123022"
slug: "a-cell-s-key-in-its-clone-is"
severity: "minor"
category: "security"
source: "agent-finding"
found_during: "the review of the experiment bundle, 2026-12-16"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/runner/cellredact.go"
remedy: "Before a launch that was handed a key returns, read the regular files of the copy's hand-off folders and of its clone outside .git, through an os.Root with no link followed, for the key's exact forms (handedKey.forms), up to a declared number of bytes; read the same way the clone's .git/config, the names of its refs, and the message of every commit the copy made, which no file outside .git holds; make a copy that holds one its cell's failure, naming the file and taking the value out of it, and never a failure that reads as the copy not having run (runner.Failure.NotRun is empty for it), so that writing the key down is no way out of being scored; and record on the trial, and in the report's limitations, how many files and bytes were past the bound, so an unread file is never taken for a clean one. The blobs of the commits a copy makes are compressed and are not read that way: say so beside it, or read them through the blobs the hand-back lists."
---

A model-matrix cell's key is looked for by its exact value in the transcript, the answer's file and a failure's text alone. What else the copy leaves, its clone and the other files of its hand-off folder, is screened for the shapes of known keys when it is handed back, so a key of no known shape that the model wrote to a file there is kept with the copy.
