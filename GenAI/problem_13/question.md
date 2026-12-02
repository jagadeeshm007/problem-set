# Problem 13 — The Same Ideas with LangChain (LCEL) + LangGraph

**GenAI Day 7 · Medium · ~1h30m** · `make frameworks` first (installs langchain-core 1.x + langgraph 1.x)

## Why
You've now built chunking, retrieval, tool calling, a graph runtime with interrupts, and structured output by hand.
Rebuild a slice of it with the frameworks you use at work and notice the mapping: LCEL `|` = function composition,
`RunnablePassthrough.assign` = state threading, `ToolNode` = your Registry, `InMemorySaver` + `interrupt_before` = your
problem 9 checkpointer. This is the vocabulary interviewers expect, *and* you'll know what's underneath.

## What you implement — `src/lc_app.py`
1. `build_title_chain`: prompt | model | parser | strip
2. `build_retriever`: `InMemoryVectorStore` + `DeterministicFakeEmbedding` (offline, deterministic)
3. `build_rag_chain`: retrieval → formatted, cited context → answer + source ids
4. `build_agent`: LangGraph `MessagesState` agent with `ToolNode`, `tools_condition`, a checkpointer and a
   **human-approval interrupt** before tools

Tests use LangChain's own fakes (`FakeListChatModel`, `GenericFakeChatModel`) plus an "echo model" that returns its prompt,
so you can check exactly what you send. No API keys.

## Concepts
Runnables & LCEL (`|`, `invoke`/`batch`/`stream`, `RunnableParallel`, `RunnablePassthrough.assign`, `RunnableLambda`) ·
prompt templates · output parsers · vector stores & retrievers · LangGraph `StateGraph`, `MessagesState` (reducer = `add_messages`),
prebuilt `ToolNode`/`tools_condition`, checkpointers, `thread_id`, `get_state`, interrupts & resume

## Try it with a real local model (optional, not tested)
```bash
ollama pull qwen3:4b
uv add --group frameworks langchain-ollama
# then: from langchain_ollama import ChatOllama; model = ChatOllama(model="qwen3:4b").bind_tools([get_weather])
```

## Interview drill
1. What does LangGraph give you over a plain `while` loop agent? (checkpointing, interrupts, streaming, durability)
2. `add_messages` reducer: how does it handle message ids (update vs append)?
3. When would you NOT use LangChain? (thin wrappers, performance, debugging opacity, or a stable internal SDK)
4. How do you trace and evaluate a LangGraph app in production? (LangSmith/OpenTelemetry traces, eval datasets per node)

## Stretch
- Swap `interrupt_before` for the newer `interrupt()` function inside a node, and resume with `Command(resume=...)`.
- Add structured output: `model.with_structured_output(MyPydanticModel)` with a real model.
