// A Claude Code dynamic workflow: fan a review out to one subagent per file, then summarize.
// Copy it to .claude/workflows/review-track.js and run `/review-track` to use it for real.
//
// Runtime API (globals): agent(prompt, {label, phase, schema}) → Promise<result | null (if the agent failed)>,
// pipeline(items, ...stages), parallel(thunks), phase(title), log(msg), args (the input).
// Rules: `export const meta = {...}` first, as a PURE literal; no Date.now() / Math.random() (they throw: runs must
// be replayable); no imports, no filesystem; the script body ends with a `return`.
//
// TODO: implement (see ../question.md for the exact contract the tests check)
export const meta = {
  name: 'TODO',
  description: 'TODO',
}

return null
