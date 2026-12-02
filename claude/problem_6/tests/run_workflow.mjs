// PROVIDED test harness: a mock of the documented workflow runtime. Usage: node run_workflow.mjs <script> <argsJSON> <failFile>
import { readFileSync } from 'node:fs'

const [, , scriptPath, argsJSON, failFile] = process.argv
const src = readFileSync(scriptPath, 'utf8')
const m = src.match(/^\s*(?:\/\/.*\n|\s)*export const meta = (\{[\s\S]*?\n\})\n/)
if (!m) { console.log(JSON.stringify({ error: 'script must start with `export const meta = {...}`' })); process.exit(0) }
if (/[`$]|\bfunction\b|=>|\w\(/.test(m[1])) { console.log(JSON.stringify({ error: 'meta must be a pure literal' })); process.exit(0) }
const meta = Function(`return (${m[1]})`)()
const body = src.slice(m.index + m[0].length)

const calls = []
const phases = []
let inflight = 0, peak = 0
async function agent(prompt, opts = {}) {
  calls.push({ prompt, label: opts.label, phase: opts.phase, schema: opts.schema })
  inflight++; peak = Math.max(peak, inflight)
  await new Promise(r => setTimeout(r, 5))
  inflight--
  const label = opts.label || ''
  if (label.startsWith('review:')) {
    const file = label.slice(7)
    if (file === failFile) return null
    const n = file.length % 3
    return { file, issues: Array.from({ length: n }, (_, i) => ({ line: 10 * (i + 1), severity: i ? 'minor' : 'major', message: `issue ${i} in ${file}` })) }
  }
  if (label === 'summary') return { markdown: `# Report\n${prompt.length} chars of findings` }
  return null
}
async function pipeline(items, ...stages) {
  return Promise.all(items.map(async it => { let v = it; for (const s of stages) { if (v == null) return null; v = await s(v) } return v }))
}
async function parallel(thunks) { return Promise.all(thunks.map(t => t())) }
function phase(t) { phases.push(t) }
function log() {}

const realNow = Date.now, realRandom = Math.random
Date.now = () => { throw new Error('Date.now() is not allowed in workflows') }
Math.random = () => { throw new Error('Math.random() is not allowed in workflows') }
let result, error = null
try {
  const AsyncFunction = (async () => {}).constructor
  result = await new AsyncFunction('agent', 'pipeline', 'parallel', 'phase', 'log', 'args', body)(agent, pipeline, parallel, phase, log, JSON.parse(argsJSON))
} catch (e) { error = String(e) }
Date.now = realNow; Math.random = realRandom
console.log(JSON.stringify({ meta, result, error, calls, phases, peak }))
