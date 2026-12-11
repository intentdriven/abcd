---
schema_version: 1
id: "iss-2612111650057157"
slug: "abcd-ahoy-connect-refuses-a-key-pasted"
severity: "minor"
category: "observation"
source: "user-observation"
found_during: "manual-capture"
origin: researcher-authored
production_mode: hand-written
found_at: "abcd ahoy connect, the hidden key prompt"
remedy: "Trim white space from both ends of a key read at the hidden prompt or from a pipe, say on stderr that it was trimmed, and still refuse white space inside the key. Grounds: common CLIs that read pasted tokens (gh auth login --with-token, the AWS and gcloud credential prompts) trim surrounding white space; a key never carries it, so trimming loses nothing."
resolution: "ahoy connect trims white space at either end of a pasted or piped key and says so in one grey line; white space inside the key is still refused before any call"
impact: fix
resolved_by:
  commit: "7dccde5f90"
---

abcd ahoy connect refuses a key pasted at its hidden prompt when the paste carries a space or line break at either end, which copying a key from a cloud console commonly adds. The person's first live Vertex setup failed this way and had to be re-run with the key piped through tr.
