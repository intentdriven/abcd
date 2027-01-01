// Release-gate semantic detector — the iss-35 brief↔surface cross-check.
//
// This is a HOST-RUN agent-harness workflow, not a CI step and not a standalone
// executable: it spawns LLM checker agents, so it runs in the maintainer's agent
// harness at release time. The deterministic gates run in CI (see
// ../../../.github/workflows/release.yml); this is the semantic half. It reports
// DISCREPANCIES between the design brief's surface prose and the shipped binary's
// actual behaviour; the maintainer records the verdict as a signed, sha-keyed
// VSA-shaped receipt (see this directory's README.md and the design of record,
// ../plans/2026-07-11-iss35-semantic-release-gate.md).
//
// Invoke with args = the pinned input manifest
// (.abcd/development/release-gate/manifest.json): { briefDocs, commands, agents,
// surfaces, prompt, ... }. The manifest pins the run's inputs (iss-122) — the
// doc list, the command and agent rosters, the directions, and the prompt
// (context + both direction templates) are fixed there rather than composed ad
// hoc here, and the checker count follows from the lists, so two honest
// runs of the same tier examine the same scope. It cannot pin the findings: the
// checkers are LLM agents, and their count and classes vary between runs on
// identical inputs (iss-2608231409595789). The receipt echoes the manifest's
// sha256 as manifestHash and the depth it ran at as tier; receipt_gate refuses a
// receipt whose manifestHash mismatches or whose tier is too shallow for the
// release's impact class.
export const meta = {
  name: 'iss35-brief-surface-crosscheck',
  description: 'Bidirectional brief↔surface reconciliation detector (iss-35 semantic gate)',
  phases: [
    { title: 'CheckBrief', detail: 'per brief doc: verify every surface claim against the binary/tree' },
    { title: 'CheckSurface', detail: 'per real surface: find its brief home' },
    { title: 'Merge', detail: 'dedup + classify discrepancies' },
  ],
}
const input = typeof args === 'string' ? JSON.parse(args) : args
const FINDINGS = {
  type: 'object', additionalProperties: false,
  properties: {
    item: { type: 'string' },
    discrepancies: { type: 'array', items: {
      type: 'object', additionalProperties: false,
      properties: {
        where: { type: 'string', description: 'file:line or verb/skill name' },
        claim: { type: 'string', description: 'what the record claims (or omits)' },
        reality: { type: 'string', description: 'what the binary/tree actually shows' },
        class: { type: 'string', enum: ['false-claim','undocumented-surface','fictional-layout','criterion-violation','stale-count'] },
      }, required: ['where','claim','reality','class'] } },
  }, required: ['item','discrepancies'],
}
// Prompt text comes from the manifest, not from here: the context and both
// direction templates are pinned in manifest.json (with their own promptHash) so
// the prompt cannot drift between runs. The templates carry ${...} placeholders
// as literal text: the context's ${commands} and ${agents} are filled once from
// the manifest's sorted rosters, and the direction templates per checker. The
// rosters sit outside the prompt text, one name per line, so a branch adding a
// surface edits neither the prompt nor its hash (iss-2610150526192138).
const fill = (tmpl, subs) =>
  Object.entries(subs).reduce((s, [k, v]) => s.split('${' + k + '}').join(v), tmpl)
const CTX = fill(input.prompt.context, {
  commands: input.commands.join(', '),
  agents: input.agents.join(', '),
})
const briefFindings = input.briefDocs.map(doc => () => agent(
  `${CTX}\n\n${fill(input.prompt.directionA, { doc })}`,
  { label: `brief:${doc.split('/').pop()}`, phase: 'CheckBrief', schema: FINDINGS }))
const surfFindings = input.surfaces.map(s => () => agent(
  `${CTX}\n\n${fill(input.prompt.directionB, { 's.name': s.name, 's.kind': s.kind, 's.probe': s.probe })}`,
  { label: `surface:${s.name}`, phase: 'CheckSurface', schema: FINDINGS }))
// Two invocation-only keys ride beside the manifest in args, so the manifest
// file (and the manifestHash a receipt echoes) is unchanged by them:
//   concurrency — a positive integer bounding how many checkers run at once. A
//     run under an agent ceiling passes its own bound; absent, every checker is
//     started together and the harness's pool decides (iss-2609240646556459).
//   results — an array of checker returns ({ item, discrepancies }) gathered by
//     hand. When given, no checker is spawned and the merge below runs over
//     them, so a hand-run calls the merge rather than re-typing it.
// Either way the answers must cover every name in briefDocs and surfaces
// exactly once: hand results that do not are refused, and a started run that
// does not returns incomplete: true with the answers it has.
// The bound changes when checkers run, never which ones or with what prompt.
// A concurrency that is present but not a positive integer (the string "3", 0,
// 2.5) is refused rather than read as absent: read as absent it would start
// every checker at once, the unbounded run the caller passed a bound to avoid.
if (input.concurrency !== undefined && input.concurrency !== null &&
    !(Number.isInteger(input.concurrency) && input.concurrency > 0)) {
  throw new Error(`concurrency must be a positive integer, got ${JSON.stringify(input.concurrency)}`)
}
const bound = input.concurrency ?? 0
const runBounded = async (thunks, n) => {
  if (!n || n >= thunks.length) return parallel(thunks)
  const out = []
  for (let i = 0; i < thunks.length; i += n) out.push(...(await parallel(thunks.slice(i, i + n))))
  return out
}
// mergeFindings is the one merge: dedup on `where` plus the first sixty
// characters of `claim`, first occurrence kept, tallied by class. A result
// without a `discrepancies` array is refused by name rather than skipped: a
// skipped entry would read as a checker that found nothing.
const mergeFindings = results => {
  const merged = []
  const seen = new Set()
  results.forEach((r, i) => {
    if (!Array.isArray(r?.discrepancies)) {
      throw new Error(`checker result ${i} (item ${JSON.stringify(r?.item)}) has no discrepancies array`)
    }
  })
  for (const r of results) for (const d of r.discrepancies) {
    const k = `${d.where}|${d.claim.slice(0,60)}`
    if (seen.has(k)) continue
    seen.add(k); merged.push({ item: r.item, ...d })
  }
  return { count: merged.length, byClass: merged.reduce((m,d)=>(m[d.class]=(m[d.class]||0)+1,m),{}), discrepancies: merged }
}
// The merge counts only what it is given, so the answers are first held to the
// names the lists in args expect, in the order the checkers are started: a
// checker that never answered must not read as one that found nothing
// (iss-2612311744393573).
const expected = [...input.briefDocs, ...input.surfaces.map(s => s.name)]
const refuseIncomplete = (returned, problems) => {
  log(`${expected.length} checkers expected, ${returned} returned`)
  if (!expected.length) problems.push('briefDocs and surfaces name nothing to check')
  if (problems.length) {
    throw new Error(`the cross-check is incomplete, ${expected.length} checkers expected, ${returned} returned; ${problems.join('; ')}`)
  }
  return { expected: expected.length, returned }
}
// Hand-gathered results carry only their item to be matched by.
const checkHandResults = results => {
  const times = new Map(expected.map(name => [name, 0]))
  const unknown = []
  for (const r of results) {
    if (times.has(r?.item)) times.set(r.item, times.get(r.item) + 1)
    else unknown.push(JSON.stringify(r?.item) ?? 'an entry with no item')
  }
  const missing = expected.filter(name => times.get(name) === 0)
  const repeated = expected.filter(name => times.get(name) > 1)
  const problems = []
  if (missing.length) problems.push(`missing: ${missing.join(', ')}`)
  if (repeated.length) problems.push(`repeated: ${repeated.join(', ')}`)
  if (unknown.length) problems.push(`unknown: ${unknown.join(', ')}`)
  return refuseIncomplete(results.length, problems)
}
// A checker this script started is known by its position. The item it returns is
// the model's own text: one that is the end of another expected item from a '/' on, or holds
// another's whole name anywhere, bounded by what cannot be part of a name, says the answer may be
// about that other one, so it is left out; one naming nothing expected is a misspelling, and the
// answer is accepted under the expected name. A dead checker's answer is null.
// A name stands whole where no letter, digit, '_', '-' or '.' runs into it; a '.' that ends a
// sentence after it does not.
const namesWhole = (text, name) => {
  for (let at = text.indexOf(name); at >= 0; at = text.indexOf(name, at + 1)) {
    if (!/[\w.-]$/.test(text.slice(0, at)) && !/^\.?[\w-]/.test(text.slice(at + name.length))) return true
  }
  return false
}
const checkStarted = answers => {
  const dead = []
  const mixed = []
  const accepted = []
  expected.forEach((name, i) => {
    const a = answers[i]
    if (!a) {
      dead.push(name)
    } else if (a.item !== name && expected.some(n => n !== name && (n.endsWith(`/${a.item}`) || namesWhole(String(a.item), n)))) {
      mixed.push(`checker for ${name} answered as ${JSON.stringify(a.item)}`)
    } else {
      if (a.item !== name) log(`checker for ${name} answered as ${JSON.stringify(a.item)}; accepted by its position`)
      accepted.push({ item: name, discrepancies: a.discrepancies })
    }
  })
  const returned = expected.length - dead.length
  log(`${expected.length} checkers expected, ${returned} returned`)
  const problems = []
  if (!expected.length) problems.push('briefDocs and surfaces name nothing to check')
  if (dead.length) problems.push(`no answer from: ${dead.join(', ')}`)
  problems.push(...mixed)
  return { problems, accepted, returned }
}
let all, checkers
if (Array.isArray(input.results)) {
  all = input.results
  log(`${all.length} hand-gathered checker results supplied; no checker spawned`)
  checkers = checkHandResults(all)
} else {
  if (bound) log(`running ${expected.length} checkers at most ${bound} at a time`)
  const started = checkStarted(await runBounded([...briefFindings, ...surfFindings], bound))
  if (started.problems.length) {
    // An incomplete run hands back what it collected, in the shape `results`
    // takes, and none of the keys a receipt is made from.
    log(`the cross-check is incomplete: ${started.problems.join('; ')}`)
    return { incomplete: true, problems: started.problems, expected: expected.length, accepted: started.accepted.length, answers: started.accepted }
  }
  all = started.accepted
  checkers = { expected: expected.length, returned: started.returned }
}
const result = { ...mergeFindings(all), checkers }
log(`${result.count} unique discrepancies`)
return result
