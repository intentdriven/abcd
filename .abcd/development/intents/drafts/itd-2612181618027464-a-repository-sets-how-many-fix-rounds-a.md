---
id: itd-2612181618027464
slug: a-repository-sets-how-many-fix-rounds-a
spec_id: null
kind: null
suggested_kind: null
reclassification_history: []
builds_on: []
severity: minor
impact: breaking
origin: researcher-authored
production_mode: hand-written
---

# Fix rounds escalate, then stop at five

## Press Release

> A repository sets how many fix rounds a change may take, and abcd escalates before it stops. By default a change takes up to three fix rounds at the fixer's normal effort, then up to two more at one effort level higher, and abcd stops after the fifth. The first three rounds try every finding a fix can reach cheaply; after the third, minor and nitpick findings still standing are filed as open issues and not worked again, and the last two rounds work only security, major and critical findings. When the rounds run out, a security, major or critical finding still standing goes back to the person and everything else is filed, so nothing a review found is ever dropped.

## Why This Matters

> A lane's fix rounds are already a setting (`pace.fix_rounds`, five when nothing sets it, by the ruling of 2 December), but every round runs at the same effort and works every finding until the cap, where a security, major or critical finding hands the lane back and the rest are filed (capdefer). Repeated rounds of model-made fixes drift: a 2026 study of multi-round repair found regressions mostly from restructuring and round three the best place to stop (https://arxiv.org/abs/2608.13404). Spending two more rounds polishing nitpicks after the third costs tokens and risks that drift for little; spending them at higher effort on what still matters is where the extra rounds pay.

## Mechanism

> We expect escalating rounds to land more changes without losing findings because rounds four and five spend more effort on fewer, weightier findings, and every finding they stop working is filed rather than dropped. This would be shown wrong if, over the next thirty lanes that reach round four, the share handed back to the person did not fall against the thirty before the change, or if any finding a review raised was neither fixed nor filed.

## Scope Conditions

- Build and drain lanes abcd runs (`abcd build`, `abcd drain`), whose validators return findings with a severity.
- Two round keys, read in today's per-key order (the flag, then the repository's file, then the person's machine file, then the bundled default): `pace.fix_rounds`, the total, default five, and `--fix-rounds` beside it, now bounded to five where they accept up to sixty-four today, which is why the impact is breaking; and a new `pace.fix_rounds_base`, the rounds at base effort, default three. The extra rounds are the total less the base. Where the total is below the base, the base is taken as the total, so every round runs at base effort and none is raised; only a base set explicitly above a total set in the same layer is refused, naming both keys and the file. A repository's base may not be set below the base the person's machine file or the bundled default gives, and a repository's total may not be set above a total the person's machine file sets, so a checkout can neither turn base rounds into raised-effort rounds nor add raised-effort rounds the person capped; either value is skipped with a warning naming the key and the file. Wherever this intent says round three, it means the last base round.
- The effort step (zero, one or two levels, default one) is read from the person's machine config or the bundled default alone, as reviewer effort is today, because a higher effort spends the person's budget and a repository's committed file is the less trusted layer; a repository may only lower it. A step past the top level runs at the top level and says so.
- The effort raised is the implementer's, the role that makes the fixes. Today it runs with no class and at the harness's default effort, so its base is a new machine-only key for the implementer's effort; where the person sets none the base is `high`, the default effort the person named in their ruling, so by default rounds four and five run at `xhigh`. The validators keep their own classes and efforts. Effort is raised only where the route can pass an effort to the model; a route that cannot records the round as run at the effort it has.
- A handed-back lane writes no record: the person ruled on 16 December that a drain hand-back writes no intent and no new issue (dcn-2612161143490004). The findings set aside after round three stay in the lane's run record and are listed in the hand-back for the person or the technical facilitator to process; only a lane that lands files them.

## Acceptance Criteria

- **Given** a repository that sets nothing, **when** a lane's validators fail its first round, **then** the lane takes up to three fix rounds at the implementer's base effort (`high` where the person sets none), then up to two more one effort level above it (`xhigh`), and takes no sixth. *(Proposed from the person's ruling of 18 December.)*
- **Given** a repository whose `.abcd/config.json` sets `pace.fix_rounds` or `pace.fix_rounds_base`, **when** a lane runs, **then** it uses those values by the per-key order, the total never above five; a base set above a total in the same layer, or a value outside its bounds, is refused naming each key, the value and the file, and a total below the base takes the base down to it; a repository base below the machine or bundled base is skipped with a warning, and so is a repository total above the total the person's machine file sets, naming the key and the file in each case. *(Proposed.)*
- **Given** a repository whose `.abcd/config.json` sets an effort step above the one the person's machine config or the bundled default gives, **when** a lane runs, **then** the repository's value is skipped with a warning naming the key and the file, and the person's step is used; a repository value at or below it is used. *(Proposed.)*
- **Given** findings standing after round three, **when** round four is briefed, **then** each minor and nitpick finding is filed as an open issue naming its lane and round and is left out of the brief, and only security, major and critical findings are worked. A minor finding that reads as a security matter is read as a security finding by the cap's existing rule, so it is worked in rounds four and five and never set aside, and is kept off the public ledger as the cap keeps it today. The set-aside findings ride the landing's records commit; when the lane is handed back instead, they stay in its run record and the hand-back lists them, writing no record. *(Proposed from the person's ruling of 18 December.)*
- **Given** only minor and nitpick findings standing after round three, **when** the round ends, **then** the lane lands without a fourth round and files them. *(Proposed.)*
- **Given** a finding a later round's validators raise again after it was set aside for the same lane, **when** the lane files its findings, **then** it is filed once, keyed on the lane and the finding rather than the round. *(Proposed.)*
- **Given** `--fix-rounds` of 0, 1 or 2 with no base set anywhere, **when** a lane runs, **then** it takes that many rounds, all at base effort, and is not refused, as it is not today. *(Proposed.)*
- **Given** a config above five rounds in total, a machine effort step above two, or `--fix-rounds` above five, **when** a lane starts, **then** it is refused naming the key or flag, the value and the bound. *(Proposed.)*
- **Given** rounds one to three, **when** a fix round is briefed, **then** every finding is in the brief whatever its severity, so a small, cheap fix is attempted while the lane is open. *(Proposed from the person's ruling of 18 December.)*
- **Given** a lane after its last round, **when** a security, major or critical finding still stands, **then** the lane is handed back as today, to the technical facilitator, who decides it on auto and passes it to the person only for an act reserved to them; **when** none does, **then** the lane lands and every finding left is filed. *(Proposed.)*
- **Given** a round run at raised effort, **when** the run records it, **then** the round's receipt names the effort asked and, where the route reports it, the effort served. *(Proposed.)*

## Open Questions

_None recorded yet._

## Decisions

- The person ruled on 18 December: fix rounds are a per-repository setting, by default three at the normal effort and two more at one level higher, stopping after five; small, cheap fixes are attempted in rounds one to three whatever their severity, minor and nitpick findings are filed after round three and not worked again, and only major and critical findings carry on into rounds four and five, with security findings carried on beside them as the cap already treats them. They asked for this intent to be planned unattended and built as a priority on Wednesday 23 December.

## Typed Links

- refines iss-2612021201375528: the earlier fix-round cap this intent reshapes.
- Minor wording the third whole-change review left is captured as iss-2612181644066149, for the planner to settle in this text before planning, by the person's rule that minor findings are captured after round three.

## Audit Notes

_Empty. Populated by intent-auditor when intent moves to shipped/._

## Grounds

- pursued: the person expects escalating effort on fewer, weightier findings to land more lanes in five rounds than flat effort on every finding, shown wrong if the share of lanes handed back after round five does not fall over the thirty lanes after the build
