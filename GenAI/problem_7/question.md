# Problem 7 — Structured Output, Validation-and-Repair, Streaming (SSE) Parsing

**GenAI Day 4 · Medium-Hard · ~1h45m**

## Why this one is for you
Your compliance project relies on *"one LLM judge call with a strict JSON schema"*, and your analytics assistant
turns language into chart configs. The failure modes are real: prose around the JSON, fences, wrong enum values,
missing fields, and partial tool-call arguments spread across stream chunks. Native structured output (JSON mode,
schema-constrained decoding) reduces these, but you still need **validation + bounded repair** and a correct streaming parser.

## What you implement — `src/structured.py`
`extract_json` (brace matching that respects strings) · `validate` (JSON Schema subset with precise `$.a.b[2]` paths) ·
`generate_structured` (bounded repair loop that feeds errors back) · `parse_sse` (the SSE wire format) ·
`accumulate` (merge OpenAI-style streamed content and tool-call deltas by `index`).

## Concepts
JSON scanning state machine (in-string, escape) · `json.JSONDecoder.raw_decode` · recursive validation ·
`isinstance(True, int)` is True in Python! · the conversational repair pattern · SSE framing (`data:`, blank-line
separated, `[DONE]`) · streaming tool calls

<details><summary>Hint — extract_json with raw_decode</summary>

`dec = json.JSONDecoder()`; for every index `i` where `text[i]` is `{` or `[`: `try: obj, end = dec.raw_decode(text, i)`, return
on the first success. Simple and correct, including braces inside strings.
</details>

## Interview drill
1. JSON mode vs function calling vs constrained decoding (grammar/schema): reliability, latency, provider support.
2. How many repair retries would you allow in production, and what do you log or alert on?
3. Why stream at all? (time-to-first-token) How do you validate a JSON that's still streaming?
4. How would you version prompts + schemas so a change can be evaluated in CI before rollout (like your 20-call eval gate)?

## Stretch
- Partial-JSON parsing: render a chart progressively from an incomplete streamed object.
- Generate the JSON Schema from a `dataclass` / `TypedDict` (Pydantic does this; build a mini version).
