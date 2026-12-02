# Problem 8 — Tool Calling & the Agent Loop from Scratch

**GenAI Day 4 · Hard · ~2h**

## Why this one is for you
Your RAG assistant has *"an agent engine with a tool registry"*. Frameworks hide the loop. Interviewers ask
you to draw it: how schemas are produced, how parallel tool calls are fed back, what happens when a tool errors,
how you stop infinite loops, and how you bound cost. Build it with no framework and these questions become easy.

## What you implement — `src/agent.py`
1. `@tool`: JSON Schema from type hints + docstring (`typing.get_type_hints`, `get_origin`/`get_args`, `inspect.signature`).
2. `Registry`: schemas + **argument validation** + safe execution.
3. `run_agent`: the loop with parallel tool calls, error-as-observation, loop detection and a step budget.
The tests use a scripted fake LLM, so no API key is needed.

## Concepts
`inspect` & `typing` introspection · `Literal`, `Optional`, `X | None` (`types.UnionType`) · decorators that attach metadata ·
the OpenAI/Anthropic tool-call message protocol (assistant `tool_calls` → `tool` messages with `tool_call_id`) ·
ReAct loop · guardrails: step budgets, loop detection, error feedback

<details><summary>Hint — Optional detection</summary>

```python
origin, args = get_origin(tp), get_args(tp)
if origin in (Union, types.UnionType) and type(None) in args:
    tp = next(a for a in args if a is not type(None)); optional = True
```
</details>

## Interview drill
1. How do you stop an agent from looping forever or running up cost? (step/token budgets, loop detection, timeouts)
2. A tool returns 2MB of JSON. What do you do before putting it into the context? (truncate, summarize, paginate, filter fields)
3. Parallel tool calls: when must you NOT run them in parallel? (dependencies, side effects, idempotency)
4. How do you secure tools? (allow-lists, argument validation, confirmation for writes, least-privilege credentials, prompt injection via tool results)
5. Single agent with many tools vs multi-agent: when does splitting help?

## Stretch
- Run the tool calls concurrently with `asyncio.gather` while keeping the output order.
- Swap the fake LLM for a real one via Ollama (`ollama pull qwen3:4b`; OpenAI-compatible endpoint at `localhost:11434/v1`).
