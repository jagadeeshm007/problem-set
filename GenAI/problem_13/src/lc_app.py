"""Problems 1–12 built everything from scratch. Now rebuild the same ideas with the frameworks you use at
work (LangChain LCEL + LangGraph) and see what they do for you, and what they hide.

Install: make frameworks   (or: uv sync --group frameworks)
Versions verified: langchain-core 1.8, langgraph 1.2.
"""

from __future__ import annotations

from langchain_core.language_models import BaseChatModel
from langchain_core.runnables import Runnable
from langchain_core.tools import BaseTool

SUMMARY_SYSTEM = "You rewrite analytics questions as a short chart title."
RAG_SYSTEM = "Answer ONLY from the context. Cite sources as [doc N].\n\nContext:\n{context}"


def build_title_chain(model: BaseChatModel | Runnable) -> Runnable:
    """LCEL: ChatPromptTemplate([("system", SUMMARY_SYSTEM), ("human", "{question}")]) | model | StrOutputParser()
    | strip whitespace.   chain.invoke({"question": "..."}) -> str"""
    # TODO: implement
    raise NotImplementedError


def build_retriever(texts: list[str], k: int = 2):
    """An InMemoryVectorStore over `texts` using DeterministicFakeEmbedding(size=128) (no model download),
    returned as a retriever with search_kwargs={"k": k}. Each Document's metadata = {"id": <index in texts>}."""
    # TODO: implement
    raise NotImplementedError


def build_rag_chain(model: BaseChatModel | Runnable, retriever) -> Runnable:
    """chain.invoke("question") -> {"answer": str, "sources": [doc ids in retrieval order]}
    The prompt is ChatPromptTemplate([("system", RAG_SYSTEM), ("human", "{question}")]) where context is the
    retrieved docs formatted as lines "[doc <id>] <text>" joined with "\\n".
    Hint: RunnableParallel / RunnablePassthrough.assign, and keep the docs around for "sources"."""
    # TODO: implement
    raise NotImplementedError


def build_agent(model: BaseChatModel | Runnable, tools: list[BaseTool]):
    """A LangGraph agent over MessagesState:
        START -> "agent" (model.invoke(state["messages"]) -> {"messages": [reply]})
        "agent" -> "tools" if the last message has tool_calls else END   (langgraph.prebuilt.tools_condition)
        "tools" (langgraph.prebuilt.ToolNode(tools)) -> "agent"
    Compiled with an InMemorySaver checkpointer and interrupt_before=["tools"], so a human approves every tool call.
    Usage: app.invoke({"messages": [...]}, config) pauses before tools; app.invoke(None, config) resumes."""
    # TODO: implement
    raise NotImplementedError
