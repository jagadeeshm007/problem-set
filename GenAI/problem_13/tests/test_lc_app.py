import pathlib
import sys

import pytest

pytest.importorskip("langchain_core", reason="run `make frameworks` (uv sync --group frameworks)")
pytest.importorskip("langgraph", reason="run `make frameworks` (uv sync --group frameworks)")

from langchain_core.language_models.fake_chat_models import FakeListChatModel, GenericFakeChatModel  # noqa: E402
from langchain_core.messages import AIMessage, HumanMessage, ToolMessage  # noqa: E402
from langchain_core.runnables import RunnableLambda  # noqa: E402
from langchain_core.tools import tool  # noqa: E402

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parents[1] / "src"))
import lc_app  # noqa: E402

DOCS = [
    "user_signup fires when registration completes",
    "add_to_cart carries sku and price",
    "E5003 means the payment gateway timed out",
    "session_start fires on app open",
]


def echo_model():
    """A fake 'model' that answers with the full prompt it received, so tests can inspect the prompt."""
    return RunnableLambda(lambda pv: AIMessage(content=pv.to_string()))


def test_title_chain():
    chain = lc_app.build_title_chain(FakeListChatModel(responses=["   Signup funnel, last 7 days \n"]))
    assert chain.invoke({"question": "funnel of signups last week"}) == "Signup funnel, last 7 days"
    prompt = lc_app.build_title_chain(echo_model()).invoke({"question": "dau by city"})
    assert lc_app.SUMMARY_SYSTEM in prompt and "dau by city" in prompt


def test_retriever_finds_exact_doc():
    r = lc_app.build_retriever(DOCS, k=2)
    docs = r.invoke(DOCS[2])
    assert len(docs) == 2
    assert docs[0].page_content == DOCS[2] and docs[0].metadata["id"] == 2


def test_rag_chain_builds_cited_context():
    chain = lc_app.build_rag_chain(echo_model(), lc_app.build_retriever(DOCS, k=2))
    out = chain.invoke(DOCS[2])
    assert set(out) == {"answer", "sources"}
    assert out["sources"][0] == 2 and len(out["sources"]) == 2
    assert f"[doc 2] {DOCS[2]}" in out["answer"], "context lines must look like [doc N] text"
    assert "Answer ONLY from the context" in out["answer"]


@tool
def get_weather(city: str) -> str:
    """Get the weather for a city."""
    return f"31C and sunny in {city}"


def test_agent_with_human_approval():
    model = GenericFakeChatModel(messages=iter([
        AIMessage(content="", tool_calls=[{"name": "get_weather", "args": {"city": "Pune"}, "id": "call_1"}]),
        AIMessage(content="It's 31C and sunny in Pune."),
    ]))
    app = lc_app.build_agent(model, [get_weather])
    cfg = {"configurable": {"thread_id": "t1"}}

    app.invoke({"messages": [HumanMessage("weather in Pune?")]}, cfg)
    snap = app.get_state(cfg)
    assert snap.next == ("tools",), "must pause before running tools"
    assert snap.values["messages"][-1].tool_calls[0]["args"] == {"city": "Pune"}

    final = app.invoke(None, cfg)  # human approved -> resume
    msgs = final["messages"]
    assert [type(m) for m in msgs] == [HumanMessage, AIMessage, ToolMessage, AIMessage]
    assert msgs[2].content == "31C and sunny in Pune" and msgs[2].tool_call_id == "call_1"
    assert msgs[-1].content == "It's 31C and sunny in Pune."
    assert app.get_state(cfg).next == ()
