---
id: dcn-2612010902318859
slug: close-183-open-issue-records-in-one
date: 2026-12-01
---
2026-12-01 — Close 183 open issue records in one records-only change: 109 as fixed (each with its fixing commit and, through --shipped-in, the first release that carried it, so none enters tonight's changelog), 70 as duplicates pointing at the record that carries the finding on, and 4 as obsolete or declined under the decision that removed their premise. Grounds: forty read-only agents proposed each close against main at 6f268a0, and a second set of eight agents tried to prove every proposal wrong; only those both agreed on are closed, and 30 confirmed duplicates whose text holds detail their target lacks stay open until that detail is carried over. No record is reserved one by one because none is held by a live reservation and the change touches records only. To reverse: git revert the change, which moves every record back to open/.
