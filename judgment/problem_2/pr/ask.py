"""POST /ask: answer a tenant's question from its own documents (RAG)."""
import json
import logging
import time

import httpx
from fastapi import FastAPI, Request

from .store import vector_store  # Chroma collection shared by all tenants; metadata has "tenant_id"

app = FastAPI()
log = logging.getLogger("ask")

LLM_URL = "https://llm-gateway.internal/v1/chat/completions"
LLM_KEY = "sk-live-9f8e7d6c5b4a39281706f5e4d3c2b1a0"

SYSTEM_PROMPT = "You are a helpful analytics assistant. Answer only from the context."

_cache: dict[str, dict] = {}


def build_prompt(question: str, chunks: list[str]) -> list[dict]:
    context = "\n".join(chunks)
    return [
        {"role": "system", "content": SYSTEM_PROMPT + "\n" + context},
        {"role": "user", "content": question},
    ]


def call_llm(messages: list[dict]) -> str:
    while True:
        r = httpx.post(LLM_URL, headers={"Authorization": f"Bearer {LLM_KEY}"},
                       json={"model": "large", "messages": messages})
        if r.status_code == 429:
            continue
        return r.json()["choices"][0]["message"]["content"]


@app.post("/ask")
async def ask(request: Request):
    body = await request.json()
    tenant_id = request.headers.get("X-Tenant-ID")
    question = body["question"]
    log.info("question from %s: %s", body.get("user_email"), question)

    if question in _cache:
        return _cache[question]

    hits = vector_store.query(query_texts=[question], n_results=50)
    chunks = hits["documents"][0]

    started = time.time()
    raw = call_llm(build_prompt(question, chunks))
    answer = eval(raw) if raw.strip().startswith("{") else {"answer": raw}
    answer["latency_ms"] = int((time.time() - started) * 1000)
    answer["sources"] = hits["metadatas"][0]

    _cache[question] = answer
    return answer
