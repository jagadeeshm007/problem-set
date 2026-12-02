# Problem 9 — Build a LangGraph-style Runtime: State, Reducers, Checkpoints, Interrupts

**GenAI Day 5 · Hard · ~2h**

## Why this one is for you
Your analytics assistant runs on **LangGraph**. Using it is one skill; being able to explain its execution model is
what separates senior candidates: "What is a reducer? Why does `messages` use `add`? How do checkpoints enable
human-in-the-loop and time travel? What's a thread? Why is there a recursion limit?" You also used **Temporal** for
durable workflows, and checkpoint/resume here is the same idea in miniature.

## What you implement — `src/graph.py`
`StateGraph` (nodes, edges, conditional edges, reducers, compile-time validation) → `CompiledGraph`
(`invoke`, `stream`, `resume`, `next_node`) + `MemoryCheckpointer` (a deep-copied snapshot after every node).

## Execution model (what LangGraph does, simplified)
```
state = copy(input); node = entry
loop:
    if node == END: finish
    if node in interrupt_before (and not the node we're resuming into):
        ensure the latest checkpoint says next=node (write one only if it doesn't); return state
    update = nodes[node](state)            # partial update
    state  = apply(update, reducers)       # per-key merge
    node   = next(node, state)             # edge or router
    checkpoint(state, next=node, step+=1)
```

## Concepts
Graph validation · reducers (overwrite vs append) · immutability & `copy.deepcopy` · checkpointing per thread ·
interrupt/resume (human approval before a side effect like a refund) · recursion limits · streaming node updates ·
durable execution (Temporal's event-history replay vs snapshotting)

## Interview drill
1. Checkpoint-per-step (LangGraph) vs event-history replay (Temporal): how does each recover after a crash, and what does each require from your code (determinism)?
2. Why must a node with side effects (sending an email) be idempotent if you resume after a crash?
3. Where would you put a guardrail/approval step in an agent that can issue refunds?
4. What's in an agent's state and what should *not* be (secrets, huge tool outputs)?

## Stretch
- `get_state_history` + **time travel**: resume from an *older* checkpoint with a modified state (a fork).
- A SQLite checkpointer (persist across processes) using `sqlite3` + `json`.
- Parallel fan-out: a node with multiple outgoing edges that run in the same "superstep".
