---
schema_version: 1
id: "iss-2612261914275198"
slug: "acting-alone-on-an-advisory-needs-its"
severity: "minor"
category: "process"
source: "agent-finding"
found_during: "merge of joint2-1225 into checkcopy3-1226"
origin: researcher-authored
production_mode: hand-written
found_at: "internal/core/embargo/forge.go"
remedy: "Give abcd a read whose own code fetches each open advisory, keeps only the author's login, asks GitHub whether that login is a collaborator, and prints for each advisory nothing but inside or outside the project, with no word of the report and not the login, counting a missing author or a refused or failed call as outside; step 3 of spc-2612241812552429 plans such a collaborator check for its own pass, and the pages then rest their checks on the answer."
---

Since the ruling on outsiders' text, what auto lets a session do to an advisory unasked depends on the origin of each report its checks would have to read, settled while that report stays unread, and abcd has nothing that would settle it (dcn-2612261914214273, adr-2612241302351648 rule 1). GitHub's REST documentation gives a repository security advisory's author in the field author, in the same response as summary and description, and no parameter that asks for some fields only. Whether a login is a collaborator is a second call, GET /repos/{owner}/{repo}/collaborators/{username}, answering 204 for yes and 404 for no and needing push access. What it costs is waiting: an act the person granted is left until their return.
